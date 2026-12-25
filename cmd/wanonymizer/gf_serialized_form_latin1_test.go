package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Q-022.AC-01, Q-022.AC-05 (Q-022 F-04, F-06): under SET NAMES latin1, a
// PHP-serialized definition with non-ASCII letters is read, whether its s:
// counts the bytes of the dump or the UTF-8 bytes. The entries of the form
// take its field types: a choice and a prefix with such a letter stay, and
// a typed one becomes filler. The s: of a new name with an accent counts as
// the others of its definition do: a sender's name, and in
// gf_form_revisions, whose rest is swept, a value under a name hint too.
func TestALatin1SerializedDefinitionTypesTheEntriesOfItsForm(t *testing.T) {
	form := func(str func(string) string, sender, first string) string {
		s := func(k, v string) phpElem { return phpElem{k, str(v)} }
		choice := func(v string) phpElem {
			return phpElem{"choices", gfPHPList(phpArr([]phpElem{s("text", v), s("value", v)}))}
		}
		return phpArr([]phpElem{s("title", "Caf\xe9"), {"fields", gfPHPList(
			phpArr([]phpElem{s("type", "radio"), {"id", "i:1;"}, choice("Caf\xe9 \x80")}),
			phpArr([]phpElem{s("type", "name"), {"id", "i:2;"}, {"inputs", gfPHPList(phpArr([]phpElem{s("id", "2.2"), choice("Se\xf1or")}))}}),
		)}, {"notifications", phpArr([]phpElem{{"5a1", phpArr([]phpElem{s("fromName", sender)})}})}, s("first_name", first)})
	}
	utf8Str := func(v string) string { return fmt.Sprintf("s:%d:\"%s\";", len(latin1Text(v)), v) }
	values := []struct {
		key, value string
		kept       bool
	}{{"1", "Caf\xe9 \x80", true}, {"1", "M\xfcller", false}, {"2.2", "Se\xf1or", true}, {"2.2", "M\xfcller", false}}
	for _, c := range []struct {
		name string
		str  func(string) string
	}{{"bytes of the dump", phpStr}, {"UTF-8 bytes", utf8Str}} {
		var rows []string
		for i, v := range values {
			rows = append(rows, fmt.Sprintf("(%d,1,%d,'%s',%s,'')", i+1, i+1, v.key, sqlStr(v.value)))
		}
		// Enough senders that some French name of the run has an accent.
		var forms, revisions []string
		for i := range 40 {
			v := sqlStr(form(c.str, fmt.Sprintf("Rcnry Sender %d", i), fmt.Sprintf("Kcnry%d", i)))
			forms = append(forms, fmt.Sprintf("(%d,%s,NULL,'{}','{}')", i+1, v))
			revisions = append(revisions, fmt.Sprintf("(%d,%d,%s,'2026-12-01 10:00:00')", i+1, i+1, v))
		}
		dump := q008Latin1Dump(t, [][2]string{{"wp_gf_entry_meta", strings.Join(rows, ",")}, {"wp_gf_form_meta", strings.Join(forms, ",")},
			{"wp_gf_form_revisions", strings.Join(revisions, ",")}})
		t.Run(c.name, func(t *testing.T) {
			r, raw := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "gf latin1 serialized form", "--locale", "fr")
			mustExit(t, r, 0)
			meta := gfMeta(t, r.stdout, "wp_gf_entry_meta")
			for i, v := range values {
				checkQ008Value(t, fmt.Sprintf("entry %s of %q", v.key, v.value), meta[fmt.Sprint(i+1)][v.key], v.value, v.kept)
			}
			// text returns the string at the key of a definition.
			text := func(v, key string) string {
				_, after, _ := strings.Cut(v, phpStr(key))
				_, after, _ = strings.Cut(after, `:"`)
				value, _, _ := strings.Cut(after, `";`)
				return value
			}
			senders, firsts := 0, 0 // the new names with an accent
			for i, row := range wooRows(t, r.stdout, "wp_gf_form_meta") {
				sender, kept := text(row[1], "fromName"), fmt.Sprintf("Kcnry%d", i)
				if want := form(c.str, sender, kept); row[1] != want || sender == "" || strings.Contains(sender, "Rcnry") {
					t.Errorf("gf_form_meta %s: %q, want %q with a new sender", row[0], row[1], want)
				}
				revision := wooRowByID(t, r.stdout, "wp_gf_form_revisions", row[0])[2]
				first := text(revision, "first_name")
				if want := form(c.str, sender, first); revision != want || first == "" || first == kept {
					t.Errorf("gf_form_revisions %s: %q, want %q with a new first name", row[0], revision, want)
				}
				if latin1Text(sender) != sender {
					senders++
				}
				if latin1Text(first) != first {
					firsts++
				}
			}
			if senders == 0 || firsts == 0 {
				t.Errorf("%d new sender names and %d new first names have an accent: the test needs one of each", senders, firsts)
			}
			assertNoLatin1Typed(t, r, raw)
		})
	}
}

// latin1Text returns v, text in MySQL's latin1, in UTF-8.
func latin1Text(v string) string {
	var b strings.Builder
	for i := range len(v) {
		if v[i] == 0x80 {
			b.WriteRune('\u20ac')
			continue
		}
		b.WriteRune(rune(v[i]))
	}
	return b.String()
}
