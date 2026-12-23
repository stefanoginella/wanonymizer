package main

import (
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// The _form texts of two Contact Form 7 6.2.6 forms of one site (R-014):
// a radio and a checkbox tag with free_text; a select, a checkbox, and a
// radio tag without it; a tag with pipes, which stores the part after
// the first |; a select whose choices hold an apostrophe, double quotes
// in single quotes, and an entity, which is stored as the tag writes it;
// and a select whose choices only a filter gives (data:), so that the
// dump holds none. The second form has a tag of the same name as the
// first, with another choice: a Flamingo message names no form.
const (
	q008CF7Form = "<label> Size [radio your-size free_text default:1 \"Kcnry small\" \"Kcnry large\" \"Kcnry other\"] </label>\n" +
		"[checkbox* your-topic free_text \"Kcnry billing\" \"Kcnry support\" \"Kcnry more\"]\n" +
		"[select your-area \"Kcnry north\" \"Kcnry south\"]\n" +
		"[checkbox your-day \"Kcnry monday\" \"Kcnry tuesday\"]\n" +
		"[radio your-time \"Kcnry morning\" \"Kcnry evening\"]\n" +
		"[checkbox your-plan \"Basic plan|kcnry-basic\" \"Gold plan|kcnry|gold\"]\n" +
		"[select your-snack \"Kcnry don't know\" 'Kcnry \"fine\"' \"Fish &amp; Chips\"]\n" +
		"[select your-country data:countries]\n" +
		"[submit \"Send\"]"
	q008CF7SecondForm = "[radio your-time \"Kcnry midnight\"] [submit \"Send\"]"
)

// q008CF7Case is the value of one tag in one Flamingo message: a list,
// as Flamingo stores a checkbox or a radio, or a plain string, as it
// stores a select; kept tells which of the values are choices.
type q008CF7Case struct {
	tag    string
	plain  bool
	values []string
	kept   []bool
}

// stored returns the value as Flamingo stores it.
func (c q008CF7Case) stored() string {
	if c.plain {
		return c.values[0]
	}
	return q008PHPList(c.values...)
}

var q008CF7Cases = []q008CF7Case{
	// free_text: the typed text follows the posted choice.
	{"your-size", false, []string{"Kcnry other Rcnry-size typed by the visitor"}, []bool{false}},
	{"your-size", false, []string{"Kcnry small Rcnry-direct posted text"}, []bool{false}},
	{"your-size", false, []string{"Kcnry other"}, []bool{true}},
	{"your-size", false, []string{"Kcnry small"}, []bool{true}},
	{"your-topic", false, []string{"Kcnry billing", "Kcnry more Rcnry-topic typed by the visitor"}, []bool{true, false}},
	{"your-topic", false, []string{"Kcnry support", "Kcnry more"}, []bool{true, true}},
	// No free_text (D-01): an old value, or a choice of another tag.
	{"your-area", true, []string{"Kcnry south"}, []bool{true}},
	{"your-area", true, []string{"Rcnry-area old answer"}, []bool{false}},
	{"your-area", true, []string{"Kcnry monday"}, []bool{false}},
	{"your-day", false, []string{"Kcnry tuesday", "Rcnry-day old answer"}, []bool{true, false}},
	{"your-time", false, []string{"Kcnry evening"}, []bool{true}},
	{"your-time", false, []string{"Kcnry midnight"}, []bool{true}},
	{"your-time", false, []string{"Rcnry-time old answer"}, []bool{false}},
	// Pipes: the part after the first | is stored.
	{"your-plan", false, []string{"kcnry-basic", "kcnry|gold"}, []bool{true, true}},
	{"your-plan", false, []string{"Rcnry-plan old answer"}, []bool{false}},
	// Quotes and entities in a choice.
	{"your-snack", true, []string{"Kcnry don't know"}, []bool{true}},
	{"your-snack", true, []string{`Kcnry "fine"`}, []bool{true}},
	{"your-snack", true, []string{"Fish &amp; Chips"}, []bool{true}},
	// A tag with no choice in the dump.
	{"your-country", true, []string{"Rcnry-country filled at page load"}, []bool{false}},
}

// The message whose values sit in the older _fields key, after those of
// q008CF7Cases, one per message from q008CF7FirstMessage on.
const (
	q008CF7FirstMessage = 400
	q008CF7OldMessage   = 500
)

// q008CF7OldFields are the values of the older message, by tag.
var q008CF7OldFields = []q008CF7Case{
	{"your-size", false, []string{"Kcnry other Rcnry-oldsize typed"}, []bool{false}},
	{"your-topic", false, []string{"Kcnry billing", "Kcnry more Rcnry-oldtopic typed"}, []bool{true, false}},
	{"your-area", true, []string{"Rcnry-oldarea answer"}, []bool{false}},
	{"your-snack", true, []string{"Kcnry don't know"}, []bool{true}},
}

// q008CF7Dump returns a dump with the two forms and their messages.
func q008CF7Dump(t *testing.T) []byte {
	t.Helper()
	meta := []string{
		"(1,300,'_form'," + sqlStr(q008CF7Form) + ")",
		"(2,301,'_form'," + sqlStr(q008CF7SecondForm) + ")",
	}
	posts := []string{formPostRow("300", "wpcf7_contact_form"), formPostRow("301", "wpcf7_contact_form")}
	add := func(post int, key, value string) {
		meta = append(meta, fmt.Sprintf("(%d,%d,%s,%s)", len(meta)+1, post, sqlStr(key), sqlStr(value)))
		posts = append(posts, formPostRow(strconv.Itoa(post), "flamingo_inbound"))
	}
	for i, c := range q008CF7Cases {
		add(q008CF7FirstMessage+i, "_field_"+c.tag, c.stored())
	}
	var old []phpElem
	for _, c := range q008CF7OldFields {
		v := c.stored()
		if c.plain {
			v = phpStr(v)
		}
		old = append(old, phpElem{c.tag, v})
	}
	add(q008CF7OldMessage, "_fields", phpArr(old))
	return formsDumpOf(t, [][2]string{
		{"wp_postmeta", strings.Join(meta, ",")},
		{"wp_posts", strings.Join(posts, ",")},
	})
}

// Q-008.AC-01 (D-01; B-067; risk: personal data stays in the output,
// P×I 9): in a default and a --strict run, a value of a Contact Form 7
// checkbox, radio, or select tag in a Flamingo message that is no choice
// of its tag becomes filler of its byte length: the choice and the typed
// text of a free_text tag, an old value, a choice of another tag, and
// each value of a tag whose choices the dump does not hold. A choice is
// kept byte for byte, also beside a typed value in one list, in the
// second form's tag of the same name, and as the part after a pipe. The
// older _fields key with values takes the same rule. No typed text
// reaches the output, stderr, or the --report JSON, and each serialized
// value still reads as PHP reads it.
func TestAContactForm7ValueThatIsNoChoiceOfItsTagBecomesFiller(t *testing.T) {
	dump := q008CF7Dump(t)
	for _, mode := range q008Modes {
		t.Run(mode.name, func(t *testing.T) {
			r, raw := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "q008 cf7 "+mode.name, mode.extra...)
			mustExit(t, r, 0)
			meta := wooMeta(t, r.stdout, "wp_postmeta")

			for i, c := range q008CF7Cases {
				where := fmt.Sprintf("_field_%s of %q", c.tag, c.values)
				got := meta[strconv.Itoa(q008CF7FirstMessage+i)]["_field_"+c.tag]
				if c.plain {
					checkQ008Value(t, where, got, c.values[0], c.kept[0])
				} else {
					checkQ008PHPList(t, where, got, c.values, c.kept)
				}
			}

			old := plainLeaves(t, "_fields", meta[strconv.Itoa(q008CF7OldMessage)]["_fields"])
			for _, c := range q008CF7OldFields {
				for i, v := range c.values {
					path := c.tag
					if !c.plain {
						path += "/" + strconv.Itoa(i)
					}
					checkQ008Value(t, "_fields "+path, old[path], v, c.kept[i])
				}
			}

			assertNoQ008Canary(t, dump, r, raw)
		})
	}
}
