// Package dump is the only package that reads the input dump and writes
// the output dump.
package dump

import "os"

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
