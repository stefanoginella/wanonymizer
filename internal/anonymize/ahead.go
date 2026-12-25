package anonymize

import (
	"runtime"
	"sync"
	"sync/atomic"

	"github.com/stefanoginella/wanonymizer/internal/dump"
	"github.com/stefanoginella/wanonymizer/internal/rewrite"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// The parallel detection of M-009 (D-01). The run reads ahead over the
// tokens of an INSERT whose values it may sweep, in batches bounded in
// bytes, and hands each batch to GOMAXPROCS workers, which run the
// sweep's detectors on every string that the sweep of its values may
// read (sweep.Sweeper.Detect): in every column of a table without a
// rule, and in a table of the pack in the columns that the run may
// sweep, so not in one whose every rule replaces, empties, or fills it. The run then takes the batch's tokens in
// order, as it takes them from the reader, and its sweep takes the spans
// from the batch instead of running the detectors (sweep.Ahead). The
// detectors are a pure function of a value, so everything with state
// stays on the run's goroutine in input order, and the output is the
// same with any number of workers and any timing. A statement that ends
// within its first batch runs inline, with no worker.
//
// Why the workers run all the detectors, not only the phone matcher to
// fill the phone cache: on the 256 MiB phone-dense dump of
// scripts/gendump on one core after T-05, a run took 14.6 s, 10.2 s
// with no phone detection, and 4.8 s with no detection at all. With the
// phone matcher alone in the workers, the tokens, emails, and IP
// addresses would keep 5.4 s of the 10.2 s on the run's goroutine (and a
// window evicted from the cache would be matched again there); with
// every detector in the workers, the run's goroutine keeps the 4.8 s of
// the tokenizer, the rules, the replacements, and the writer, which
// bound the speed on any number of cores.
//
// Memory: at most aheadBatches batches are read ahead, each holding up
// to about batchBytes of tokens (the token that fills it may take it to
// twice that) and the strings that the workers detected in them with
// their spans; a token of batchBytes or more is not copied into a batch
// but taken from the reader as it is, so the read-ahead holds a few MiB
// at most, on any machine.

const (
	// batchBytes bounds a batch: the bytes of its tokens, and
	// tokenCost for each. It is well under the 1 MiB statements of
	// mysqldump, so that each of them spans several batches.
	batchBytes = 256 << 10
	// tokenCost is what a token's entry in a batch costs, beyond its
	// bytes.
	tokenCost = 40
	// chunkBytes is about the work of one job of a worker: a batch splits
	// into about batchBytes/chunkBytes jobs, so that every worker gets one.
	chunkBytes = 16 << 10
	// aheadBatches is the most batches read ahead of the run's goroutine.
	aheadBatches = 4
)

// batchToken is a token of a batch, its bytes in the batch's arena up to
// end, from the end of the token before.
type batchToken struct {
	stmt     *dump.Statement
	end      int
	row, col int
	typ      dump.TokenType
}

// batch is a run of tokens read ahead, in input order.
type batch struct {
	toks  []batchToken
	arena []byte
	size  int // the bytes of its tokens, with tokenCost each
	// stmt is the statement read ahead; cols, by value position, the
	// columns of stmt whose values the run may sweep, nil for all.
	stmt *dump.Statement
	cols []bool
	// found holds the spans that the workers found in its strings; nil
	// for a batch that runs inline. done is closed once they are found;
	// left counts the jobs still running.
	found *sweep.Ahead
	done  chan struct{}
	left  atomic.Int64
}

func (b *batch) add(tok dump.Token) {
	b.arena = append(b.arena, tok.Raw...)
	b.toks = append(b.toks, batchToken{stmt: tok.Stmt, end: len(b.arena), row: tok.Row, col: tok.Column, typ: tok.Type})
	b.size += len(tok.Raw) + tokenCost
}

// raw returns the bytes of token i.
func (b *batch) raw(i int) []byte {
	start := 0
	if i > 0 {
		start = b.toks[i-1].end
	}
	return b.arena[start:b.toks[i].end:b.toks[i].end]
}

// token returns token i.
func (b *batch) token(i int) dump.Token {
	t := b.toks[i]
	return dump.Token{Type: t.typ, Raw: b.raw(i), Stmt: t.stmt, Row: t.row, Column: t.col}
}

// detect runs the detectors of sw on the strings of the row values of
// tokens [from, to) that the run may sweep, as the sweep of each value
// may read them, into b.found.
func (b *batch) detect(sw *sweep.Sweeper, from, to int) {
	add := func(v []byte) { sw.Detect(b.found, v) }
	for i := from; i < to; i++ {
		t := b.toks[i]
		if t.typ != dump.TokString || t.col < 0 {
			continue
		}
		if b.cols != nil && t.stmt == b.stmt && t.col < len(b.cols) && !b.cols[t.col] {
			// The run replaces, empties, or fills this value.
			continue
		}
		tok := dump.Token{Type: t.typ, Raw: b.raw(i)}
		if !tok.Empty() {
			aheadLeaves(tok.Decode(), 0, add)
		}
	}
}

// aheadLeaves calls add with each string that the sweep of v, a decoded
// value or a string inside one at depth, may run the detectors on, as
// valueSweep.value walks it: each string leaf and key of a value read
// as serialized or JSON, else v itself. A string that it adds and the
// sweep does not read costs time only.
func aheadLeaves(v []byte, depth int, add func([]byte)) {
	if depth < maxNest {
		visitor := rewrite.Visitor{
			Leaf: func(_ []string, old []byte) []byte {
				aheadLeaves(old, depth+1, add)
				return old
			},
			Key: func(old []byte) []byte {
				add(old)
				return old
			},
			// The sweep empties such a string, with no detector.
			Unreadable: func(old []byte) []byte { return old },
		}
		if rewrite.LooksSerialized(v) || rewrite.StartsSerialized(v) {
			_, _ = rewrite.WalkWith(v, visitor)
			return
		}
		if looksJSON(v) {
			if _, err := rewrite.WalkJSONWith(v, visitor); err == nil {
				return
			}
		}
	}
	add(v)
}

// job is the work of a worker: tokens [from, to) of a batch.
type job struct {
	b        *batch
	from, to int
}

// pool is the workers of a run, GOMAXPROCS of them.
type pool struct {
	sw   *sweep.Sweeper
	jobs chan job
	stop atomic.Bool
	wg   sync.WaitGroup
}

func newPool(sw *sweep.Sweeper) *pool {
	n := runtime.GOMAXPROCS(0)
	p := &pool{sw: sw, jobs: make(chan job, aheadBatches*(batchBytes/chunkBytes+1))}
	p.wg.Add(n)
	for range n {
		go p.work()
	}
	return p
}

func (p *pool) work() {
	defer p.wg.Done()
	for j := range p.jobs {
		if !p.stop.Load() {
			j.b.detect(p.sw, j.from, j.to)
		}
		if j.b.left.Add(-1) == 0 {
			close(j.b.done)
		}
	}
}

// send splits b into jobs of about chunkBytes and hands them to the
// workers.
func (p *pool) send(b *batch) {
	var jobs []job
	from, size := 0, 0
	for i := range b.toks {
		size += len(b.raw(i)) + tokenCost
		if size >= chunkBytes || i == len(b.toks)-1 {
			jobs = append(jobs, job{b: b, from: from, to: i + 1})
			from, size = i+1, 0
		}
	}
	b.left.Store(int64(len(jobs)))
	for _, j := range jobs {
		p.jobs <- j
	}
}

// close stops the workers and waits for them: a job not begun is
// skipped.
func (p *pool) close() {
	p.stop.Store(true)
	close(p.jobs)
	p.wg.Wait()
}

// readAhead gives the run the reader's tokens, read ahead in batches
// inside an INSERT whose values the run may sweep.
type readAhead struct {
	rd   *dump.Reader
	sw   *sweep.Sweeper
	pool *pool // started at the first batch that does not run inline

	// queue holds the batches read ahead, in order; the run takes the
	// tokens of queue[0], at is the next one.
	queue []*batch
	at    int
	// big is a token of batchBytes or more, read after the queue: it is
	// given as the reader gave it, and the reader is not read until it is.
	big *dump.Token
	// err is the reader's error after the queue and big, io.EOF at the
	// end of the input.
	err error
	// stmt is the statement read ahead, cols its columns whose values
	// the run may sweep (nil for all); open: its end is not read yet;
	// first: no batch of it is queued yet.
	stmt        *dump.Statement
	cols        []bool
	open, first bool
	// prev holds the spans of the batch before queue[0], for a row whose
	// tokens the run holds from it.
	prev *sweep.Ahead
	free []*batch
}

func newReadAhead(rd *dump.Reader, sw *sweep.Sweeper) *readAhead {
	return &readAhead{rd: rd, sw: sw}
}

// next returns the next token, or the reader's error. st, when not nil,
// is the INSERT that the run is inside and whose values it may sweep,
// so that its tokens up to its delimiter may be read ahead; cols, by
// value position, are the columns whose values it may sweep, nil for
// all, which the caller does not change after. A token's Raw is valid
// until the next call, as the reader's is.
func (a *readAhead) next(st *dump.Statement, cols []bool) (dump.Token, error) {
	for {
		if len(a.queue) > 0 {
			b := a.queue[0]
			if a.at < len(b.toks) {
				if a.at == 0 {
					<-b.done
					a.sw.UseAhead(b.found, a.prev)
				}
				a.at++
				return b.token(a.at - 1), nil
			}
			a.retire()
			continue
		}
		if a.big != nil {
			tok := *a.big
			a.big = nil
			return tok, nil
		}
		if a.err != nil {
			return dump.Token{}, a.err
		}
		if !a.open {
			if st == nil {
				return a.rd.Next()
			}
			a.stmt, a.cols, a.open, a.first = st, cols, true, true
		}
		a.fill()
	}
}

// retire ends queue[0], whose tokens the run has taken, and reads the
// next batch of the statement.
func (a *readAhead) retire() {
	b := a.queue[0]
	a.queue[0] = nil
	a.queue, a.at = a.queue[1:], 0
	a.prev = b.found
	b.toks, b.arena, b.size, b.found, b.done = b.toks[:0], b.arena[:0], 0, nil, nil
	b.stmt, b.cols = nil, nil
	if len(a.free) < aheadBatches+1 {
		a.free = append(a.free, b)
	}
	if a.open && a.big == nil {
		a.fill()
	}
	if len(a.queue) == 0 && !a.open {
		// The statement ends: its spans are no longer needed.
		a.prev = nil
		a.sw.UseAhead(nil, nil)
	}
}

// fill reads the tokens of the current statement into batches, until
// aheadBatches are queued, its delimiter or a token of batchBytes or
// more is read, or the reader fails. A statement that ends within its
// first batch runs inline; every other batch goes to the workers.
func (a *readAhead) fill() {
	for a.open && a.big == nil && len(a.queue) < aheadBatches {
		b := a.batch()
		b.stmt, b.cols = a.stmt, a.cols
		for b.size < batchBytes {
			tok, err := a.rd.Next()
			if err != nil {
				a.err, a.open = err, false
				break
			}
			if len(tok.Raw) >= batchBytes {
				a.big = &tok
				break
			}
			b.add(tok)
			if tok.Type == dump.TokDelimiter || tok.Stmt != a.stmt {
				// The statement's end: the tokens after it are read
				// one by one, as the run starts each statement.
				a.open = false
				break
			}
		}
		if len(b.toks) == 0 {
			a.free = append(a.free, b)
			return
		}
		if a.first && !a.open {
			b.done = closed
		} else {
			if a.pool == nil {
				a.pool = newPool(a.sw)
			}
			b.found, b.done = sweep.NewAhead(), make(chan struct{})
			a.pool.send(b)
		}
		a.first = false
		a.queue = append(a.queue, b)
	}
}

// closed is a closed channel: the done of a batch that runs inline.
var closed = func() chan struct{} {
	c := make(chan struct{})
	close(c)
	return c
}()

// batch returns an empty batch.
func (a *readAhead) batch() *batch {
	if n := len(a.free); n > 0 {
		b := a.free[n-1]
		a.free = a.free[:n-1]
		return b
	}
	return &batch{}
}

// close stops the workers, if any, and waits for them.
func (a *readAhead) close() {
	if a.pool != nil {
		a.pool.close()
		a.pool = nil
	}
	a.sw.UseAhead(nil, nil)
}
