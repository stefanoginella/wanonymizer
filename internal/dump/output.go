// Package dump is the only package that reads the input dump and writes
// the output dump.
package dump

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
)

// SameFile reports whether the paths a and b name one existing file,
// however each is spelled: through a relative path, a symbolic link, or
// another hard link. A path that cannot be stat'ed names no file, so a
// missing output path is never the input; opening or creating that
// path later reports the real error.
func SameFile(a, b string) bool {
	fa, err := os.Stat(a)
	if err != nil {
		return false
	}
	fb, err := os.Stat(b)
	if err != nil {
		return false
	}
	return os.SameFile(fa, fb)
}

// SamePath reports whether the paths a and b name one output: one
// existing file, compared as SameFile does, or, when neither exists, one
// cleaned absolute path in any case, since a case-insensitive disk
// makes the two spellings one file (D-39).
func SamePath(a, b string) bool {
	fa, errA := os.Stat(a)
	fb, errB := os.Stat(b)
	switch {
	case errA == nil && errB == nil:
		return os.SameFile(fa, fb)
	case errA == nil || errB == nil:
		return false
	}
	absA, errA := filepath.Abs(a)
	absB, errB := filepath.Abs(b)
	return errA == nil && errB == nil && strings.EqualFold(absA, absB)
}

// IsStdinFile reports whether stdin is a file, such as the file of
// "< in.sql", and path names that existing file.
func IsStdinFile(stdin io.Reader, path string) bool {
	st, ok := stdin.(interface{ Stat() (os.FileInfo, error) })
	if !ok {
		return false
	}
	fs, err := st.Stat()
	if err != nil {
		return false
	}
	fp, err := os.Stat(path)
	if err != nil {
		return false
	}
	return os.SameFile(fs, fp)
}

// WriteError is a failure to create or write an output: the dump or
// the report. It names the input of the run, the FILE as given or
// "stdin", and the output, "stdout" or the path as given, and holds no
// byte of the dump (D-15).
type WriteError struct {
	Input  string
	Output string
	Reason string
	Err    error
}

// Error reads <input>: <output>: <reason>: <cause>.
func (e *WriteError) Error() string {
	return e.Input + ": " + e.Output + ": " + e.Reason + ": " + e.Err.Error()
}

func (e *WriteError) Unwrap() error { return e.Err }

// The reasons of the write errors: fixed text.
const (
	reasonCreate = "cannot create the output"
	reasonWrite  = "cannot write the output"
	reasonCommit = "cannot save the output"
)

// File is an output file that appears at its path only when it is
// committed (D-02). It is written to a temporary file in the folder of
// its path, which Commit syncs and renames onto the path, and which
// Abort removes, so that a failed run leaves no file.
type File struct {
	path  string
	tmp   string // the temporary file's path
	input string // the input of the run, as errors name it
	f     *os.File
	saved atomic.Bool // Commit renamed the file onto the path
}

// CreateFile creates the temporary file of the output at path, in the
// folder of path. It creates no folder. input is how errors name the
// input of the run: the FILE as given, or "stdin".
func CreateFile(path, input string) (*File, error) {
	f, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".*.tmp")
	if err != nil {
		return nil, &WriteError{Input: input, Output: path, Reason: reasonCreate, Err: unwrapPath(err)}
	}
	return &File{path: path, tmp: f.Name(), input: input, f: f}, nil
}

func (f *File) error(reason string, err error) *WriteError {
	return &WriteError{Input: f.input, Output: f.path, Reason: reason, Err: err}
}

// Write writes to the temporary file.
func (f *File) Write(p []byte) (int, error) {
	if f.f == nil {
		return 0, f.error(reasonWrite, os.ErrClosed)
	}
	n, err := f.f.Write(p)
	if err != nil {
		return n, f.error(reasonWrite, unwrapPath(err))
	}
	return n, nil
}

// Commit syncs and closes the temporary file and renames it onto the
// path. When a step fails, it removes the temporary file.
func (f *File) Commit() error {
	if f.f == nil {
		return f.error(reasonCommit, os.ErrClosed)
	}
	tmp := f.f.Name()
	err := f.f.Sync()
	if e := f.f.Close(); err == nil {
		err = e
	}
	f.f = nil
	if err == nil {
		err = os.Rename(tmp, f.path)
	}
	if err != nil {
		_ = os.Remove(tmp)
		return f.error(reasonCommit, unwrapLink(err))
	}
	f.saved.Store(true)
	return nil
}

// Abort closes and removes the temporary file. After Commit or another
// Abort it does nothing.
func (f *File) Abort() error {
	if f.f == nil {
		return nil
	}
	tmp := f.f.Name()
	_ = f.f.Close()
	f.f = nil
	if err := os.Remove(tmp); err != nil && !errors.Is(err, os.ErrNotExist) {
		return f.error("cannot remove the temporary output", unwrapPath(err))
	}
	return nil
}

// Remove removes the file that Commit saved at the path, for a run that
// fails after it (D-29). Before Commit it does nothing.
func (f *File) Remove() error {
	if !f.saved.Swap(false) {
		return nil
	}
	if err := os.Remove(f.path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return f.error("cannot remove the output", unwrapPath(err))
	}
	return nil
}

// Discard removes the temporary file and, once Commit saved it, the
// file at the path, for a run that a signal ends (D-39). It is safe to
// call while another goroutine writes, commits, or aborts the file: it
// takes no lock and keeps no state, so a write that is blocked cannot
// keep it waiting.
func (f *File) Discard() {
	_ = os.Remove(f.tmp)
	if f.saved.Load() {
		_ = os.Remove(f.path)
	}
}

// unwrapLink returns the cause of a rename error, whose text would name
// the temporary file.
func unwrapLink(err error) error {
	var le *os.LinkError
	if errors.As(err, &le) {
		return le.Err
	}
	return unwrapPath(err)
}

// writeBufferSize is the size of the output's write buffer.
const writeBufferSize = 64 << 10

// The failure line of D-14: a comment line, then a statement that MySQL
// and MariaDB reject at the top level, inside a half-written INSERT, and
// inside a compound statement. The current delimiter and a line end
// follow it.
const (
	failureComment = "-- wanonymizer: the run failed; this dump is incomplete\n"
	failureLine    = "wanonymizer: run failed, dump incomplete"
)

// Output is the output dump: stdout, or the File of an -o path. It
// writes whole tokens, raw or as a replaced value, so that the bytes
// written so far end at a token's end: outside any string, name, or
// /* */ comment. It keeps in memory its write buffer and the largest
// replaced value, never a statement. Its methods are safe for
// concurrent use, so that Fail on a signal (D-28) waits for the token
// that is being written and never cuts it.
type Output struct {
	mu sync.Mutex
	// Name is how errors name the output (D-15): "stdout" or the -o path.
	Name  string
	input string // the input of the run, as errors name it
	bw    *bufio.Writer
	file  *File // nil for stdout
	err   error // the first write error; every later write returns it
	done  bool  // committed or failed

	// What Fail needs to end the output: the delimiter of the last
	// DELIMITER line, a conditional comment that is still open, and how
	// the last token ends.
	delim       []byte
	inCond      bool
	lineComment bool // the last token is a -- or # comment, without its line end
	last        byte // the last byte written; 0 before the first
	scratch     []byte
}

// CreateOutput returns the output of a run: stdout when path is "",
// else the File of path, a temporary file in its folder (D-02). input
// is how errors name the input of the run: the FILE as given, or
// "stdin".
func CreateOutput(path, input string, stdout io.Writer) (*Output, error) {
	o := &Output{Name: "stdout", input: input, delim: []byte(";")}
	w := stdout
	if path != "" {
		f, err := CreateFile(path, input)
		if err != nil {
			return nil, err
		}
		o.Name, o.file, w = path, f, f
	}
	o.bw = bufio.NewWriterSize(w, writeBufferSize)
	return o, nil
}

// WriteToken writes the token's raw bytes as they are.
func (o *Output) WriteToken(t Token) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	if err := o.write(t.Raw); err != nil {
		return err
	}
	o.lineComment = t.Type == TokComment && len(t.Raw) > 0 && t.Raw[0] != '/'
	switch t.Type {
	case TokCondOpen:
		o.inCond = true
	case TokCondClose:
		o.inCond = false
	case TokDelimiterCommand:
		// The reader checked the line: DELIMITER and one delimiter.
		if len(t.Raw) < len("DELIMITER") {
			break
		}
		if f := bytes.Fields(t.Raw[len("DELIMITER"):]); len(f) == 1 {
			o.delim = append(o.delim[:0], f[0]...)
		}
	}
	return nil
}

// WriteValue writes v, a replaced value, in place of a row value token:
// a single-quoted string whose backslash escapes, as mysqldump writes
// them, decode back to v.
func (o *Output) WriteValue(v []byte) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.scratch = appendQuoted(o.scratch[:0], v)
	if err := o.write(o.scratch); err != nil {
		return err
	}
	o.lineComment = false
	return nil
}

// WriteValueLike writes v, a value made from the bytes of the row value
// token t, such as a serialized value rewritten inside, in t's form: t's
// _charset introducer, if any, then a hex literal when t is a hex or a
// bit literal (0x… for 0x…, else X'…'), else a single-quoted string as
// WriteValue writes it. So the server reads v's kept bytes in the
// character set that it read t's in.
func (o *Output) WriteValueLike(t Token, v []byte) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	body := skipIntroducer(t.Raw)
	b := append(o.scratch[:0], t.Raw[:len(t.Raw)-len(body)]...)
	switch {
	case (t.Type == TokHex || t.Type == TokBit) && len(v) > 0 && body[0] == '0':
		b = append(b, "0x"...)
		b = appendHex(b, v)
	case t.Type == TokHex || t.Type == TokBit:
		b = append(b, "X'"...)
		b = appendHex(b, v)
		b = append(b, '\'')
	default:
		b = appendQuoted(b, v)
	}
	o.scratch = b
	if err := o.write(b); err != nil {
		return err
	}
	o.lineComment = false
	return nil
}

// appendHex appends the bytes of v as upper-case hex digits.
func appendHex(dst, v []byte) []byte {
	const digits = "0123456789ABCDEF"
	for _, c := range v {
		dst = append(dst, digits[c>>4], digits[c&0x0f])
	}
	return dst
}

func (o *Output) write(p []byte) error {
	if o.err != nil {
		return o.err
	}
	if o.done {
		return o.error(reasonWrite, os.ErrClosed)
	}
	if len(p) == 0 {
		return nil
	}
	if _, err := o.bw.Write(p); err != nil {
		return o.fail(err)
	}
	o.last = p[len(p)-1]
	return nil
}

func (o *Output) error(reason string, err error) *WriteError {
	return &WriteError{Input: o.input, Output: o.Name, Reason: reason, Err: err}
}

// fail keeps the first write error, named with the output.
func (o *Output) fail(err error) error {
	var we *WriteError
	if !errors.As(err, &we) {
		we = o.error(reasonWrite, unwrapPath(err))
	}
	o.err = we
	return we
}

// Commit ends a run that succeeded: it flushes the output and, for an
// -o path, renames the temporary file onto it.
func (o *Output) Commit() error {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.err != nil {
		o.abort()
		return o.err
	}
	if o.done {
		return o.error(reasonCommit, os.ErrClosed)
	}
	o.done = true
	if err := o.bw.Flush(); err != nil {
		o.abort()
		return o.fail(err)
	}
	if o.file != nil {
		return o.file.Commit()
	}
	return nil
}

// Fail ends a run that failed (D-02). For an -o path, it removes the
// temporary file, so no file is left. On stdout, while it is still
// writable, it ends the output with the failure line of D-14: it closes
// a conditional comment that is still open, ends the line, and writes
// the comment line and the line that makes an import fail, in the
// current delimiter. After Commit or another Fail it does nothing.
func (o *Output) Fail() error {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.done {
		return nil
	}
	if o.file != nil {
		o.done = true
		return o.file.Abort()
	}
	if o.err != nil {
		o.done = true
		return o.err
	}
	if o.inCond {
		if o.lineComment {
			_ = o.write([]byte("\n"))
		}
		_ = o.write([]byte(" */"))
	}
	if o.last != 0 && o.last != '\n' {
		_ = o.write([]byte("\n"))
	}
	_ = o.write([]byte(failureComment + failureLine))
	_ = o.write(o.delim)
	_ = o.write([]byte("\n"))
	o.done = true
	if o.err != nil {
		return o.err
	}
	if err := o.bw.Flush(); err != nil {
		return o.fail(err)
	}
	return nil
}

// Discard removes the -o file of the output, as File.Discard does,
// without waiting for a write that holds the output (D-39). On stdout
// it does nothing.
func (o *Output) Discard() {
	if o.file != nil {
		o.file.Discard()
	}
}

func (o *Output) abort() {
	o.done = true
	if o.file != nil {
		_ = o.file.Abort()
	}
}
