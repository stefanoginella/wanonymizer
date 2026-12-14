package main

import (
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-006.AC-05, D-25 (review finding F-65): in a SET NAMES latin1 dump,
// an always entry is found in its cp1252 bytes and in its UTF-8 bytes,
// as old sites store UTF-8 in latin1 tables, and an entry that cp1252
// cannot hold (Łukasz) in its UTF-8 bytes: each occurrence, in a plain
// and in a serialized value, becomes the entry's one filler, written in
// the occurrence's own form, so every value keeps its length in bytes
// and the serialized value its s: lengths.
func TestALatin1ValueLosesAnAlwaysEntryInItsCP1252AndUTF8Bytes(t *testing.T) {
	const (
		mullerUTF8 = "M\xc3\xbcller"
		mullerCP   = "M\xfcller"
		lukaszUTF8 = "\xc5\x81ukasz"
	)
	plain := "To " + mullerUTF8 + ", " + lukaszUTF8 + " and " + mullerCP + "."
	serial := func(m8, l8, mc string) string {
		return fmt.Sprintf(`a:3:{i:0;s:%d:"%s";i:1;s:%d:"%s";i:2;s:%d:"%s";}`, len(m8), m8, len(l8), l8, len(mc), mc)
	}
	dump := "-- MySQL dump 10.13  Distrib 8.4.3, for Linux (x86_64)\n" +
		"/*!40101 SET NAMES latin1 */;\n" +
		ddl("wp_acme_notes", []string{"`id` bigint unsigned NOT NULL", "`body` text NOT NULL"}) +
		insert("wp_acme_notes", "(1,'"+plain+"')", "(2,'"+serial(mullerUTF8, lukaszUTF8, mullerCP)+"')")
	dir := t.TempDir()
	cfg := writeFile(t, dir, "wanonymizer.yaml", []byte("format: 1\n"))
	writeFile(t, dir, "wanonymizer.local.yaml", []byte("format: 1\nalways:\n  - Müller\n  - Łukasz\n"))
	r, rep := wooRun(t, []byte(dump), testutil.Realistic, testutil.FileInput, "latin1 utf8 bytes", "--config", cfg)
	mustExit(t, r, 0)
	rows := rowCells(t, r.stdout, "wp_acme_notes")
	if len(rows) != 2 || len(rows[0]) != 2 || len(rows[1]) != 2 || len(rows[0][1].val) != len(plain) {
		t.Fatalf("rows of wp_acme_notes %v, want 2 of 2 values, the first of %d bytes", rows, len(plain))
	}
	got := rows[0][1].val
	at := func(s string) int { return strings.Index(plain, s) }
	m8 := got[at(mullerUTF8) : at(mullerUTF8)+len(mullerUTF8)]
	l8 := got[at(lukaszUTF8) : at(lukaszUTF8)+len(lukaszUTF8)]
	mc := got[at(mullerCP) : at(mullerCP)+len(mullerCP)]
	t.Logf("plain %q -> %q", plain, got)
	for _, c := range []struct{ name, entry, f string }{{"Müller in UTF-8", "Müller", m8}, {"Łukasz in UTF-8", "Łukasz", l8}} {
		if !utf8.ValidString(c.f) || utf8.RuneCountInString(c.f) != utf8.RuneCountInString(c.entry) || strings.EqualFold(c.f, c.entry) {
			t.Errorf("%s became %q, want a UTF-8 filler of %d characters", c.name, c.f, utf8.RuneCountInString(c.entry))
		}
	}
	if fc, ok := fromCP1252(mc); !ok || fc != m8 || mc == mullerCP {
		t.Errorf("Müller in cp1252 became %q, want the filler %q of its UTF-8 occurrence in cp1252 bytes", mc, m8)
	}
	want := strings.NewReplacer(mullerUTF8, m8, lukaszUTF8, l8, mullerCP, mc).Replace(plain)
	if got != want {
		t.Errorf("plain value %q, want %q", got, want)
	}
	if s, want := rows[1][1].val, serial(m8, l8, mc); s != want {
		t.Errorf("serialized value %q, want %q", s, want)
	}
	if j := decodeReport(t, rep); j.AlwaysReplaced == nil || *j.AlwaysReplaced != 6 {
		t.Errorf("always_replaced %v, want 6", deref(j.AlwaysReplaced))
	}
}
