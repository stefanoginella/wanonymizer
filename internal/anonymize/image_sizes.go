package anonymize

import "github.com/stefanoginella/wanonymizer/internal/dump"

// imageSizes says where the data of an attachment holds the names of its
// image sizes, by the number of names around them: 0 for a value that is
// no such data. A theme or a plugin chooses the name of a size, so a
// hint word in it (et-pb-image--responsive--phone) says nothing of the
// image file names under it (Q-018 AC-02).
type imageSizes int

const (
	// backupSizes: the value is an array of sizes.
	backupSizes imageSizes = 1
	// metadataSizes: the value holds that array under sizes.
	metadataSizes imageSizes = 2
)

// sizesOf returns the imageSizes of the value of a meta key.
func sizesOf(key []byte) imageSizes {
	switch string(key) {
	case "_wp_attachment_metadata":
		return metadataSizes
	case "_wp_attachment_backup_sizes":
		return backupSizes
	}
	return 0
}

// of returns the index in path, the names that hold a string of the
// value with the value's own first, of the name of the image size that
// holds the string, and 0 for none.
func (z imageSizes) of(path []string) int {
	n := int(z)
	if n == 0 || len(path) < n+2 || z == metadataSizes && path[1] != "sizes" {
		return 0
	}
	return n
}

// sweptSizes returns the imageSizes of tok, a value of the column named
// column in a row of a table without a rule, such as the postmeta table
// of another prefix in a --prefix run: those of the row's meta_key when
// tok is its meta_value, which comes after it.
func (r *run) sweptSizes(tok dump.Token, column string) imageSizes {
	if tok.Column == 0 {
		r.rowSizes = 0
	}
	switch column {
	case "meta_key":
		if tok.Type == dump.TokString {
			r.rowSizes = sizesOf(tok.Decode())
		}
	case "meta_value":
		return r.rowSizes
	}
	return 0
}
