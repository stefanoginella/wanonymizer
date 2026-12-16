#!/usr/bin/env python3
"""Writes internal/pseudo/fold_table.go, the generated tables of the
display-name fold (M-002 D-46).

Run it with any Python 3 (standard library only) and gofmt on the PATH:
python3 scripts/gen-fold-table.py. It is not part of make check;
run it again when the hand runs of foldBlocks in internal/pseudo/fold.go
change, or for a newer Unicode version, and commit its output.

foldCompat: each code point outside ASCII and outside the hand runs of
foldBlocks whose compatibility decomposition (NFKD), with the combining
marks (Mn, Mc, Me) dropped and each letter of the hand runs folded to
its base, is ASCII letters, digits, and spaces, folds to that ASCII in
lower case. Such as the circled, the letterlike, the Roman numeral, the
ordinal, the modifier, the ligature, and the math letters: the unicode
collations give them the primary weights of the letters they decompose
to. A code point of the hand runs keeps its hand fold: where NFKD gives
ASCII for one, it gives that fold.

Beyond NFKD, foldCompat holds each decimal digit (Nd) as its ASCII
digit, and UCA_EXTRAS: the code points that the unicode collations
compare equal to ASCII letters or digits without an NFKD to them, such
as a combining Latin small letter, an insular letter, or a negative
circled digit. foldIgnored holds UCA_IGNORED: the code points outside
the categories that the fold drops (Mn, Me, Cf, Cc) that those
collations ignore, such as the Arabic tatweel. Both lists come from a
cross-check of WEIGHT_STRING on MariaDB 11.8 under
utf8mb4_unicode_ci, utf8mb4_unicode_520_ci, and utf8mb4_uca1400_ai_ci
(the collation of MariaDB's utf8mb4_0900_ai_ci) for every assigned code
point up to U+2FFFF but the CJK, Hangul, Yi, and Tangut blocks.

singleByteCharsets: the code point of each byte 0x80 to 0xFF of each
single-byte charset of MySQL and MariaDB whose bytes hold Latin
letters and that Python has a codec for. MySQL's latin1 is cp1252,
with the five bytes that cp1252 leaves out (0x81, 0x8D, 0x8F, 0x90,
0x9D) read as the C1 controls of the same number; in the others, a
byte that the codec leaves out is "?". The tables equal
CONVERT(_<charset> X'..' USING utf8mb4) on MariaDB 11.8.
"""

import os
import re
import subprocess
import sys
import unicodedata

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
FOLD_GO = os.path.join(ROOT, "internal", "pseudo", "fold.go")
OUT_GO = os.path.join(ROOT, "internal", "pseudo", "fold_table.go")

# UCA_EXTRAS: from the first code point of each run, the ASCII fold of
# each code point of the run, as the cross-check found them. A code point
# of the hand runs must have the same fold there.
UCA_EXTRAS = [
    (0x018D, "zw"),
    (0x01BE, "ts"),
    (0x02A3, "dz"),
    (0x02A6, "ts"),
    (0x02AA, "ls lz"),
    (0x0363, "a e i o u c d h m r t v x"),
    (0x09F4, "1 2 3 4"),
    (0x0C78, "0 1 2 3 1 2 3"),
    (0x0F2A, "1 2 3 4 5 6 7 8 9 0"),
    (0x1369, "1 2 3 4 5 6 7 8 9"),
    (0x17F0, "0 1 2 3 4 5 6 7 8 9"),
    (0x19DA, "1"),
    (0x1ABF, "w"),
    (0x1ACC, "g r t"),
    (0x1D79, "g th"),
    (0x1DCA, "r"),
    (0x1DD3, "a ae ao av c d d g"),
    (0x1DDC, "k l"),
    (0x1DE0, "n"),
    (0x1DE3, "r s s z"),
    (0x1DE8, "b"),
    (0x1DEB, "f"),
    (0x1DED, "o p"),
    (0x1DF0, "u w a o u"),
    (0x2185, "6"),
    (0x24EB, "11 12 13 14 15 16 17 18 19 20 1 2 3 4 5 6 7 8 9 10 0"),
    (0x2776, "1 2 3 4 5 6 7 8 9 10 1 2 3 4 5 6 7 8 9 10 1 2 3 4 5 6 7 8 9 10"),
    (0x3007, "0"),
    (0x3021, "1 2 3 4 5 6 7 8 9"),
    (0x3248, "10 20 30 40 50 60 70 80"),
    (0xA728, "tz tz"),
    (0xA732, "aa aa ao ao au au av av av av ay ay"),
    (0xA74E, "oo oo"),
    (0xA75A, "r r"),
    (0xA760, "vy vy"),
    (0xA779, "d d f f g"),
    (0xA782, "r r s s t t"),
    (0xA79A, "a a o o u u g g k k n n r r s s"),
    (0xA7C0, "a a w w"),
    (0xA7D8, "s s"),
]
# UCA_IGNORED: the first and last code point of each run that the
# cross-check found ignored.
UCA_IGNORED = [
    (0x0640, 0x0640), (0x06DE, 0x06DE), (0x07FA, 0x07FA), (0x0824, 0x0824),
    (0x0828, 0x0828), (0x0903, 0x0903), (0x0982, 0x0983), (0x0A03, 0x0A03),
    (0x0A83, 0x0A83), (0x0B02, 0x0B03), (0x0C01, 0x0C03), (0x0C82, 0x0C83),
    (0x0D02, 0x0D03), (0x0D82, 0x0D83), (0x0F3E, 0x0F3F), (0x0F7F, 0x0F7F),
    (0x1038, 0x1038), (0x17C7, 0x17C8), (0x180A, 0x180A), (0x1B04, 0x1B04),
    (0x1B82, 0x1B82), (0x1CD3, 0x1CD3), (0x1CE1, 0x1CE1), (0x1CF2, 0x1CF3),
    (0x1CF7, 0x1CF7), (0x302E, 0x302F), (0xA880, 0xA881), (0xA983, 0xA983),
    (0xABEC, 0xABEC), (0xFC5E, 0xFC63), (0xFCF2, 0xFCF4), (0xFE70, 0xFE74),
    (0xFE76, 0xFE7F), (0xFF9E, 0xFF9F),
]

# The charsets of singleByteCharsets: the MySQL name and the Python codec.
CHARSETS = [
    ("latin1", "cp1252"),
    ("latin2", "iso8859_2"),
    ("latin5", "iso8859_9"),
    ("latin7", "iso8859_13"),
    ("cp1250", "cp1250"),
    ("cp1257", "cp1257"),
    ("cp850", "cp850"),
    ("cp852", "cp852"),
    ("macce", "mac_latin2"),
    ("macroman", "mac_roman"),
    ("hp8", "hp_roman8"),
]


def hand_runs():
    """Returns the base of each code point of foldBlocks in fold.go, ""
    for a code point that the runs keep."""
    src = open(FOLD_GO, encoding="utf-8").read()
    body = src[src.index("var foldBlocks"):src.index("// foldTables")]
    bases = {}
    for m in re.finditer(r"\{0x([0-9A-F]+), 0x([0-9A-F]+), \[\]foldRun\{(.*?)\n\t\}\},", body, re.S):
        first, last = int(m.group(1), 16), int(m.group(2), 16)
        cp = first
        for n, base in re.findall(r'\{(\d+), "([a-z]*)"\}', m.group(3)):
            for _ in range(int(n)):
                bases[cp] = base
                cp += 1
        if cp != last + 1:
            sys.exit("fold runs do not cover U+%04X to U+%04X" % (first, last))
    if not bases:
        sys.exit("no foldBlocks in " + FOLD_GO)
    return bases


def compat_fold(cp, hand):
    """Returns the ASCII fold of cp's NFKD, or None."""
    out = []
    for c in unicodedata.normalize("NFKD", chr(cp)):
        o = ord(c)
        if unicodedata.category(c).startswith("M"):
            continue
        if c.isascii() and (c.isalnum() or c == " "):
            out.append(c.lower())
        elif hand.get(o):
            out.append(hand[o])
        else:
            return None
    s = "".join(out)
    return s or None


def ignored():
    out = set()
    for first, last in UCA_IGNORED:
        out.update(range(first, last + 1))
    return out


def extras():
    out = {}
    for first, folds in UCA_EXTRAS:
        for i, f in enumerate(folds.split()):
            out[first + i] = f
    return out


def compat_table(hand):
    ign, extra = ignored(), extras()
    table = []
    for cp, f in extra.items():
        if cp in hand and hand[cp] != f:
            sys.exit("U+%04X: hand run %r, cross-check %r" % (cp, hand[cp], f))
    for cp in range(0x80, 0x110000):
        if cp in hand or cp in ign or 0xD800 <= cp <= 0xDFFF:
            continue
        s = compat_fold(cp, hand)
        if s is None and unicodedata.category(chr(cp)) == "Nd":
            s = str(unicodedata.decimal(chr(cp)))
        if cp in extra:
            if s is not None and s != extra[cp]:
                sys.exit("U+%04X: NFKD %r, cross-check %r" % (cp, s, extra[cp]))
            s = extra[cp]
        if s is not None:
            table.append((cp, s))
    return table


def charset_bytes(name, codec):
    runes = []
    for b in range(0x80, 0x100):
        try:
            runes.append(ord(bytes([b]).decode(codec)))
        except UnicodeDecodeError:
            runes.append(b if name == "latin1" else ord("?"))
    return runes


def main():
    hand = hand_runs()
    table = compat_table(hand)
    w = []
    w.append("// Code generated by scripts/gen-fold-table.py; DO NOT EDIT.\n\n")
    w.append("// Made with Python %d.%d unicodedata, Unicode %s, from the hand runs of\n"
             % (sys.version_info[0], sys.version_info[1], unicodedata.unidata_version))
    w.append("// foldBlocks in fold.go.\n\npackage pseudo\n\n")
    w.append("// foldCompat holds, in code point order, %d code points outside ASCII\n" % len(table))
    w.append("// and foldBlocks with their ASCII fold, in lower case: each one whose\n")
    w.append("// NFKD, without combining marks and with the letters of foldBlocks at\n")
    w.append("// their base, is ASCII letters, digits, and spaces; each decimal digit;\n")
    w.append("// and each one that the unicode collations of MariaDB 11.8 compare\n")
    w.append("// equal to ASCII letters or digits without such an NFKD.\n")
    w.append("var foldCompat = [...]compatFold{\n")
    for cp, s in table:
        w.append('\t{0x%04X, "%s"}, // %s\n' % (cp, s, unicodedata.name(chr(cp), "U+%04X" % cp)))
    w.append("}\n\n")
    w.append("// foldIgnored holds, in code point order, the code points outside Mn,\n")
    w.append("// Me, Cf, and Cc that the unicode collations ignore.\n")
    w.append("var foldIgnored = [...]rune{\n")
    ign = sorted(ignored())
    for i in range(0, len(ign), 8):
        w.append("\t" + " ".join("0x%04X," % r for r in ign[i:i + 8]) + "\n")
    w.append("}\n\n")
    w.append("// singleByteCharsets holds the code point of each byte 0x80 to 0xFF of\n")
    w.append("// the single-byte charsets with Latin letters: MySQL's latin1 is cp1252,\n")
    w.append("// with 0x81, 0x8D, 0x8F, 0x90, and 0x9D as C1 controls.\n")
    w.append("var singleByteCharsets = [...]singleByteCharset{\n")
    for name, codec in CHARSETS:
        runes = charset_bytes(name, codec)
        w.append('\t{"%s", [128]rune{\n' % name)
        for i in range(0, 128, 8):
            w.append("\t\t" + " ".join("0x%04X," % r for r in runes[i:i + 8]) + "\n")
        w.append("\t}},\n")
    w.append("}\n")
    with open(OUT_GO, "w", encoding="utf-8") as f:
        f.write("".join(w))
    subprocess.run(["gofmt", "-w", OUT_GO], check=True)
    print("wrote %s: %d code points" % (os.path.relpath(OUT_GO, ROOT), len(table)))


if __name__ == "__main__":
    main()
