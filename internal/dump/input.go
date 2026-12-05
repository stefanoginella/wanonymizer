package dump

import (
	"bufio"
	"compress/gzip"
	"errors"
	"io"
	"io/fs"
	"os"
)

// Input is the dump to read, a file or stdin, with gzip undone.
type Input struct {
	// Name is how errors name the input (D-15): the path as given, or
	// "stdin".
	Name string
	r    io.Reader
	gz   *gzip.Reader
	file *os.File
}

// InputName returns how errors name the input at path (D-15): the path
// as given, or "stdin" when path is "".
func InputName(path string) string {
	if path == "" {
		return "stdin"
	}
	return path
}

// OpenInput opens the dump at path, or reads stdin when path is "". It
// detects gzip by the input's first two bytes (1f 8b), and then reads
// every gzip member in turn, as UpdraftPlus writes several.
func OpenInput(path string, stdin io.Reader) (*Input, error) {
	in := &Input{Name: InputName(path)}
	src := stdin
	if path != "" {
		f, err := os.Open(path) //nolint:gosec // G304: the user names the input file
		if err != nil {
			return nil, &Error{Input: path, Reason: "cannot open the input", Err: unwrapPath(err)}
		}
		in.file = f
		src = f
	}
	br := bufio.NewReaderSize(src, readBufferSize)
	magic, err := br.Peek(2)
	if err != nil && !errors.Is(err, io.EOF) {
		_ = in.Close()
		return nil, &Error{Input: in.Name, Reason: "cannot read the input", Err: unwrapPath(err)}
	}
	if len(magic) < 2 || magic[0] != 0x1f || magic[1] != 0x8b {
		in.r = br
		return in, nil
	}
	gz, err := gzip.NewReader(br)
	if err != nil {
		_ = in.Close()
		return nil, &Error{Input: in.Name, Reason: "cannot read the gzip input", Err: unwrapPath(err)}
	}
	in.gz, in.r = gz, gz
	return in, nil
}

// Read reads the dump, with gzip undone.
func (in *Input) Read(p []byte) (int, error) { return in.r.Read(p) }

// Close closes the input file; it leaves stdin open.
func (in *Input) Close() error {
	var err error
	if in.gz != nil {
		err = in.gz.Close()
	}
	if in.file != nil {
		if e := in.file.Close(); err == nil {
			err = e
		}
	}
	return err
}

// unwrapPath returns the cause of a path error, whose text would name
// the path twice in an error that already names the input.
func unwrapPath(err error) error {
	var pe *fs.PathError
	if errors.As(err, &pe) {
		return pe.Err
	}
	return err
}
