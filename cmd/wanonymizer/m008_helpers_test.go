package main

import (
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// formsFixture is the synthetic site of M-008 in testdata/, written by
// gen-forms.py from R-011 and R-012, in mysqldump order (the Gravity
// Forms and Fluent Forms definitions after their entries): Gravity Forms
// 3.2.3.1 with its add-ons, WPForms Pro 2.0.3, Contact Form 7 6.2.6 with
// Flamingo 2.7.0, Fluent Forms 7.0.1 with Pro 6.2.4, and Ninja Forms
// 3.16.3 on the site wp_, and Gravity Forms with another form 1 on the
// site wp_2_. A canary sits in every personal or secret column, key,
// option field, and serialized or JSON field that M-008 Scope replaces,
// empties, or turns into filler. Its people:
//
//   - Ada, user 23 (login group ada), logged in: Gravity Forms entry 1
//     (an address in GB whose postcode row comes before its country row,
//     a list field, a file with its own {path, url, file_name} row under
//     the SHA-512 of the file's URL, a signature, two files in a JSON
//     list, a card, the add-on keys with card fields and a PayPal order's
//     payer, card, and shipping blocks) and her draft (a value of each
//     kind); WPForms entry 1 with its entry fields (text, rich text, a
//     Stripe card, a protected file with its wpforms_protected_files row,
//     an unmapped signature type, a deleted field 99, a second name field
//     with another person's names) and payments 1 (Stripe) and 2
//     (PayPal); Flamingo message 310 (a given and a family name, a file,
//     a hidden tag) and contact 320 from the contact form 300; Fluent
//     Forms submission 1 with its details, draft, Stripe transaction (a
//     stdClass charge with its charges copy), and a Stripe and a PayPal
//     subscription; Ninja Forms submission 400 (a zip with no country, a
//     repeater with a multibyte name, a signature, cards, passwords,
//     captchas, an unmapped file_upload type); WooCommerce order 101;
//   - Bea, a guest: Gravity Forms entry 2, an address in the US, and the
//     second draft;
//   - the notifications of every plugin, a WPForms form template's too,
//     with literal addresses in every address setting, comma lists,
//     merge tags, and sender names; plugin and staff notes; the logs and
//     queued tasks of D-09; the plugins' secret options.
const formsFixture = "forms"

// formsStdinTemplate is the expected output of the fixture on stdin:
// forms.want.sql, but for the entry values whose form definition comes
// later in the dump, which are filler (D-06).
const formsStdinTemplate = "forms.stdin.want.sql"

// formPackNames are the names of the five form packs in the not-checked
// line on the packs with rules (M-008.AC-06), beside those of
// extPackNames.
var formPackNames = []string{"Gravity Forms", "WPForms", "Contact Form 7", "Fluent Forms", "Ninja Forms"}

// formValues are the original values of the fixture that hold no canary
// marker and that the run replaces or empties: phones, IP addresses,
// postcodes, the masked card number, card digits, a card expiry, and the
// resume tokens of the two Gravity Forms drafts (32 hex digits, drawn
// again by the hash rule, D-24). None may be in the output or a report.
var formValues = []string{
	"+1 201-555-0142", "(212) 555-0187", "192.0.2.10", "198.51.100.7", "203.0.113.5", "CB1 2AB", "10001",
	"XXXXXXXXXXXX9271", "6610", "8731", "12/2029",
	"99261fb74423779be949c5f5b018cb85", "e12276eb7c11683a2f812de6b164b95f",
}

// The counts of the fixture that gen-forms.py prints (AC-04): on stdin,
// the strings of entry values filled before their form definition (the
// Gravity Forms entry meta of both sites, 25 of entry 1, 10 of entry 2,
// and 2 of site 2, the 13 of Ada's draft and the 2 of Bea's, and the
// Fluent Forms 18 entry details and 11 draft strings); and the entry
// values with no known type from a FILE (the WPForms signature in the
// entry and in its entry fields, the deleted WPForms field 99, and the
// Ninja Forms file_upload field), and on stdin those and page 12's
// _field_kcnry_color, whose post type the run does not know yet (D-32).
const (
	formsFilledBeforeDefinition = 81
	formsWithoutType            = 4
	formsWithoutTypeOnStdin     = 5
)

// The text report lines of the two counts of M-008.AC-04, each followed
// by its count; a line may go on after the count with "; " and advice.
const (
	formLineBefore  = "form entry values filled before their form definition: "
	formLineUntyped = "form entry values filled with no known field type: "
)

// formCountLines returns the counts of the text report lines that start
// with prefix.
func formCountLines(stderr []byte, prefix string) []int {
	var out []int
	for _, l := range strings.Split(string(stderr), "\n") {
		rest, ok := strings.CutPrefix(l, prefix)
		if !ok {
			continue
		}
		num, tail, _ := strings.Cut(rest, ";")
		n, err := strconv.Atoi(num)
		if err != nil || tail != "" && !strings.HasPrefix(tail, " ") {
			out = append(out, -1)
			continue
		}
		out = append(out, n)
	}
	return out
}

// checkFormCounts checks both counts of M-008.AC-04 in the text report
// on stderr and in the --report JSON raw: one line and one key each,
// holding before and untyped.
func checkFormCounts(t *testing.T, what string, stderr, raw []byte, before, untyped int) {
	t.Helper()
	rep := decodeReport(t, raw)
	for _, c := range []struct {
		key, prefix string
		got         *int
		want        int
	}{
		{"form_values_filled_before_definition", formLineBefore, rep.FormValuesFilledBeforeDefinition, before},
		{"form_values_without_type", formLineUntyped, rep.FormValuesWithoutType, untyped},
	} {
		if c.got == nil {
			t.Errorf("%s: the --report JSON has no %s, want %d", what, c.key, c.want)
		} else if *c.got != c.want {
			t.Errorf("%s: the --report JSON's %s is %d, want %d", what, c.key, *c.got, c.want)
		}
		if lines := formCountLines(stderr, c.prefix); len(lines) != 1 || lines[0] != c.want {
			t.Errorf("%s: the text report's lines %q… give %v, want one line with %d:\n%s", what, c.prefix, lines, c.want, stderr)
		}
	}
}

// gfMeta returns the values of a Gravity Forms entry meta table of dump
// by entry ID and meta key.
func gfMeta(t *testing.T, dump []byte, table string) map[string]map[string]string {
	t.Helper()
	m := map[string]map[string]string{}
	for _, r := range wooRows(t, dump, table) {
		if m[r[2]] == nil {
			m[r[2]] = map[string]string{}
		}
		m[r[2]][r[3]] = r[4]
	}
	return m
}

// ffDetails returns the Fluent Forms entry details of submission 1 by
// field_name/sub_field_name, the sub-field left out when it is empty.
func ffDetails(t *testing.T, dump []byte) map[string]string {
	t.Helper()
	m := map[string]string{}
	for _, r := range wooRows(t, dump, "wp_fluentform_entry_details") {
		key := r[3]
		if r[4] != "" {
			key += "/" + r[4]
		}
		m[key] = r[5]
	}
	return m
}

// wpEntryFields returns the WPForms entry field values of entry 1 by
// field ID.
func wpEntryFields(t *testing.T, dump []byte) map[string]string {
	t.Helper()
	m := map[string]string{}
	for _, r := range wooRows(t, dump, "wp_wpforms_entry_fields") {
		m[r[3]] = r[4]
	}
	return m
}

// The columns of the fixture's tables that the tests read, by position.
const (
	gfEntryIP, gfEntrySourceURL, gfEntryUserAgent = 7, 8, 9
	gfDraftUUID, gfDraftEmail                     = 0, 1
	gfDraftIP, gfDraftSubmission                  = 4, 6
	wpEntryFieldsJSON, wpEntryIP, wpEntryUA       = 8, 12, 13
	wpEntryUUID, wpPaymentTitle                   = 14, 15
	ffResponse, ffSourceURL, ffIP                 = 3, 4, 10
	ffDraftResponse, ffDraftIP                    = 6, 10
	ffTxPayerName, ffTxPayerEmail, ffTxCardLast4  = 2, 3, 12
	ffTxNote, ffSubResponse                       = 19, 9
	postContent, postTitle, postName              = 4, 5, 11
	wpProtectedHash, wpProtectedFile              = 4, 5
	wpRestrictionPassword                         = 3
)

// The originals of Ada's data in the fixture.
const (
	formAdaEmail = "rcnry.ada@mail.test"
	formAdaPhone = "+1 201-555-0142"
)

// reFromLine is Flamingo's _from: a name and an email in <>.
var reFromLine = regexp.MustCompile(`^(.+) <([^<>]+)>$`)

// flamingoSlug returns the post_name that Flamingo 2.7.0 gives a contact
// of email (class-contact.php): the email with @ as -, through
// WordPress's sanitize_title, which writes it in lower case, turns each .
// into -, drops every character but a-z, 0-9, _, and -, and folds runs
// of - into one, without one at either end.
func flamingoSlug(email string) string {
	s := strings.ToLower(strings.ReplaceAll(email, "@", "-"))
	s = strings.ReplaceAll(s, ".", "-")
	var b strings.Builder
	for _, r := range s {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '_' || r == '-' {
			b.WriteRune(r)
		}
	}
	return strings.Trim(regexp.MustCompile(`-+`).ReplaceAllString(b.String(), "-"), "-")
}

// isFillerOf reports whether v is filler of the byte length of orig, and
// not orig.
func isFillerOf(v, orig string) bool {
	return v != orig && len(v) == len(orig) && reFillerText.MatchString(v)
}
