package anonymize

import (
	"strings"

	"github.com/stefanoginella/wanonymizer/internal/dump"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// keyedData says which value of WordPress a row holds, by its key: one in
// which a developer, not a person, chose some names, and a setting sits
// under each of them (Q-019 AC-04). 0 is every other value. In the cron
// option, the name of a hook (acme_send_email), and in the data of an
// attachment, the name of an image size (acme_email_header), can hold a
// hint word, which says nothing of the setting.
type keyedData uint8

const (
	// cronOption: by time, by hook, and by the digest of its arguments,
	// each event.
	cronOption keyedData = iota + 1
	// attachmentData holds the image sizes by name, under sizes.
	attachmentData
	// attachmentBackup holds the image sizes by name, as they were before
	// an edit of the image in WordPress.
	attachmentBackup
)

// keyValueColumns are the names of the two columns of a table that hold a
// row's key and its value: those of WordPress, and two short pairs that
// plugins use. docs/sweep.md prints the same pairs.
var keyValueColumns = [...]struct{ key, value string }{
	{"option_name", "option_value"},
	{"meta_key", "meta_value"},
	{"key", "value"},
	{"name", "value"},
}

// keyedRows holds, by keyedData, the key column and the key of its row.
var keyedRows = [...]struct{ column, key string }{
	cronOption:       {"option_name", "cron"},
	attachmentData:   {"meta_key", "_wp_attachment_metadata"},
	attachmentBackup: {"meta_key", "_wp_attachment_backup_sizes"},
}

// keyedDataOf returns the keyedData of the value of a row whose column
// named column holds key.
func keyedDataOf(column string, key []byte) keyedData {
	for d := cronOption; int(d) < len(keyedRows); d++ {
		if string(key) == keyedRows[d].key && strings.EqualFold(column, keyedRows[d].column) {
			return d
		}
	}
	return 0
}

// rowData is what a row's key says of its value.
type rowData struct {
	keyedData
	// key is the key, in a table without a rule, where the value is swept
	// with the name of its column (sweep.Field.RowKey); else "".
	key string
}

// keyedRow returns the rowData of the value of the current row, which is
// swept with the name of its key, in the column of position keyCol, -1 for
// none.
func (r *run) keyedRow(keyCol int) rowData {
	if keyCol < 0 {
		return rowData{}
	}
	return rowData{keyedData: keyedDataOf(r.cols[keyCol].name, r.row.keyName)}
}

// sweptData returns the rowData of tok, a value of the column named column
// in a row of a table without a rule, such as the postmeta table of another
// prefix in a --prefix run. It takes the values of each row in order, as it
// learns the key before the value: a value that comes before its key has
// none.
func (r *run) sweptData(tok dump.Token, column string) rowData {
	if tok.Column == 0 {
		r.rowKeys = [len(keyValueColumns)]rowData{}
	}
	for i, c := range keyValueColumns {
		switch {
		case strings.EqualFold(column, c.value):
			return r.rowKeys[i]
		case strings.EqualFold(column, c.key):
			if tok.Type == dump.TokString {
				key := tok.Decode()
				r.learnKey(c.value, rowData{keyedDataOf(column, key), string(key)})
			}
			return rowData{}
		}
	}
	return rowData{}
}

// learnKey records d for the value of the current row in the column named
// value. Of two keys for one value, one that names a user counts, as a miss
// would leak (Q-019 D-21).
func (r *run) learnKey(value string, d rowData) {
	for i, c := range keyValueColumns {
		if c.value == value && (r.rowKeys[i].key == "" || sweep.UserField(d.key)) {
			r.rowKeys[i] = d
		}
	}
}

// setting reports whether the string at path, the names that hold it with
// the value's own first, is a setting that no name hint covers: the
// schedule of an event, or the mime-type of an image size. path is that of
// a string outside of JSON, whose lists add no name to it.
func (d keyedData) setting(path []string) bool {
	if d == cronOption {
		// The digest tells an event from the arguments of one in the first
		// form of the option, which had none: [time][hook][args].
		return len(path) == 5 && path[4] == "schedule" && isDigest(path[3])
	}
	i := d.sizeName(path)
	return i > 0 && len(path) == i+2 && path[i+1] == "mime-type"
}

// sizeName returns the index in path, the names that hold a string of the
// value with the value's own first, of the name of the image size that
// holds the string, and 0 for none.
func (d keyedData) sizeName(path []string) int {
	switch {
	case d == attachmentData && len(path) > 3 && path[1] == "sizes":
		return 2
	case d == attachmentBackup && len(path) > 2:
		return 1
	}
	return 0
}

// isDigest reports whether s is an MD5 digest as PHP writes it: 32
// hexadecimal digits in lower case.
func isDigest(s string) bool {
	return len(s) == 32 && strings.Trim(s, "0123456789abcdef") == ""
}
