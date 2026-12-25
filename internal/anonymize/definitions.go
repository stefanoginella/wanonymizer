package anonymize

import (
	"github.com/stefanoginella/wanonymizer/internal/rewrite"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// withDefinitions returns v, a visitor of the strings inside a value, so
// that s knows of each of them whether it is a setting of a form field
// definition, which no name hint covers (Q-019 AC-03). When the value is
// itself a string of another value, a list at its top is read as one that
// is no text: a listed setting that holds a list as serialized or JSON text
// keeps the strings directly in it (D-09), and no other string gets what
// the outer string is.
func (s *valueSweep) withDefinitions(v rewrite.Visitor) rewrite.Visitor {
	v.At = s.at
	v.Mark = sweep.NameMarks
	v.Marked = func(h rewrite.Holder) { s.at = h }
	return v
}
