package anonymize

import (
	"github.com/stefanoginella/wanonymizer/internal/rewrite"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// withDefinitions returns v, a visitor of the strings inside a value, so
// that s knows before each of them whether it is a setting of a form
// field definition, which no name hint covers (Q-019 AC-03). A string
// that is a value of its own, such as one that PHP serialized twice,
// keeps what its outer string is.
func (s *valueSweep) withDefinitions(v rewrite.Visitor) rewrite.Visitor {
	v.Mark = sweep.NameMarks
	v.Marked = func(own, group uint8) { s.noHint = sweep.FieldSetting(own, group) }
	return v
}
