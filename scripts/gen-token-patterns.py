#!/usr/bin/env python3
"""Writes internal/sweep/tokens_gen.go, the token patterns of the sweep
(M-004 D-08, D-11), from the rule file of Betterleaks.

Run it from anywhere with Python 3.11 or later (standard library only),
and go and gofmt on the PATH, on the rule file of the tag below:

    python3 scripts/gen-token-patterns.py <path>/betterleaks.toml

The rule file is config/betterleaks.toml of the Betterleaks tag TAG
(https://github.com/betterleaks/betterleaks, MIT License); its notice is
internal/sweep/LICENSE-betterleaks. It is not part of make check: run it
again for a newer tag, change TAG, and commit its output.

It keeps the fixed-prefix rules, those that find a token by its own
shape, each with its regex, its keywords (the lower-case words that a
value must hold for the rule to run), and its secret group. It leaves
out, and counts on stderr:

- the generic rules (their id starts with "generic");
- the rules that find a value by the name before it, such as
  `abuseipdb ... = <hex>` (their regex holds the assignment group of
  Betterleaks' semi-generic rules): a name is the name hints' job;
- the rules that find a value with no fixed prefix by a provider's or a
  command's word some characters before it, such as
  `bitly ... token ... <hex>` or `curl ... -H "Authorization: ..."`
  (their regex holds a run of any characters before the secret group):
  they cut hex digests and other text after such a word;
- the rules of one file type (a path), and the rules that Betterleaks
  does not report on their own (skipReport), such as client IDs;
- the rules with no regex;
- the rules whose regex Go's regexp (RE2) does not compile.

The validate blocks (online checks) and the filters, the token
efficiency one included, are not read: a kept rule is its regex alone.
"""

import json
import os
import re
import subprocess
import sys
import tomllib

TAG = "v1.10.1"
SOURCE = "config/betterleaks.toml"

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
OUT_GO = os.path.join(ROOT, "internal", "sweep", "tokens_gen.go")
RE2CHECK = os.path.join(ROOT, "scripts", "re2check.go")

# ASSIGNMENT is the group that Betterleaks' semi-generic rules put
# between a name and its value.
ASSIGNMENT = r"(?:=|>|:{1,3}=|\|\||:|=>|\?=|,)"


# GAP is a run of any characters: . or [\s\S] or (?:.|[\n\r]) with a
# repeat, as in "bitly(?:.|[\n\r]){0,32}?".
GAP = re.compile(r"(?:\.|\[\\s\\S\]|\(\?:\.\|\[\\n\\r\]\)|\(\?s:\.)(?:\*|\+|\{)")


def capture_starts(regex):
    """Returns the offsets of the ( of each capturing group of regex."""
    out, i, esc, cls = [], 0, False, False
    while i < len(regex):
        c = regex[i]
        if esc:
            esc = False
        elif c == "\\":
            esc = True
        elif cls:
            cls = c != "]"
        elif c == "[":
            cls = True
        elif c == "(" and (regex[i + 1 : i + 2] != "?" or regex[i + 1 : i + 3] == "?P"):
            out.append(i)
        i += 1
    return out


def found_at_a_distance(rule):
    """Reports whether a rule's regex holds a run of any characters before
    its secret group: the group of secretGroup, else the first."""
    starts = capture_starts(rule["regex"])
    group = rule.get("secretGroup", 0)
    at = group - 1 if group > 0 else 0
    if at >= len(starts):
        return False
    return GAP.search(rule["regex"][: starts[at]]) is not None


def left_out(rule):
    """Returns why a rule is left out before the RE2 check, or None."""
    if rule["id"].startswith("generic"):
        return "generic"
    if "regex" not in rule:
        return "no regex"
    if "path" in rule:
        return "one file type"
    if rule.get("skipReport"):
        return "not reported on its own"
    if ASSIGNMENT in rule["regex"]:
        return "found by the name before it"
    if found_at_a_distance(rule):
        return "found by a word some characters before it"
    return None


def re2_errors(patterns):
    """Returns, per pattern, "" or the error of Go's regexp.Compile."""
    out = subprocess.run(
        ["go", "run", RE2CHECK],
        input=json.dumps(patterns).encode(),
        capture_output=True,
        check=True,
        cwd=ROOT,
    )
    errs = json.loads(out.stdout)
    if len(errs) != len(patterns):
        sys.exit("re2check: %d results for %d patterns" % (len(errs), len(patterns)))
    return errs


def go_string(s):
    """Returns s as a Go string literal: raw where it can be."""
    if "`" not in s and "\r" not in s:
        return "`" + s + "`"
    if not s.isascii():
        sys.exit("a pattern with a backquote and non-ASCII characters")
    # An ASCII JSON string is a Go string with the same value.
    return json.dumps(s)


def main():
    if len(sys.argv) != 2:
        sys.exit("usage: python3 scripts/gen-token-patterns.py <betterleaks.toml>")
    with open(sys.argv[1], "rb") as f:
        rules = tomllib.load(f)["rules"]

    reasons = {"not RE2": 0}
    candidates = []
    for rule in rules:
        why = left_out(rule)
        if why:
            reasons[why] = reasons.get(why, 0) + 1
        else:
            candidates.append(rule)
    errs = re2_errors([r["regex"] for r in candidates])
    kept = []
    for rule, err in zip(candidates, errs):
        if err:
            reasons["not RE2"] = reasons.get("not RE2", 0) + 1
            print("not RE2: %s: %s" % (rule["id"], err), file=sys.stderr)
        else:
            kept.append(rule)

    for why in sorted(reasons):
        print("left out, %s: %d" % (why, reasons[why]), file=sys.stderr)
    print("kept: %d of %d" % (len(kept), len(rules)), file=sys.stderr)

    w = []
    w.append("// Code generated by scripts/gen-token-patterns.py; DO NOT EDIT.\n\n")
    w.append("// Source: %s of Betterleaks %s\n" % (SOURCE, TAG))
    w.append("// (https://github.com/betterleaks/betterleaks), Copyright (c) 2026\n")
    w.append("// Zachary Rice, MIT License: see LICENSE-betterleaks in this folder.\n")
    w.append("// %d of its %d rules, regex and keywords only. Left out:\n" % (len(kept), len(rules)))
    for k in sorted(reasons):
        w.append("//   - %s: %d\n" % (k, reasons[k]))
    w.append("//\n")
    w.append("// The project's own rules, not from Betterleaks, are in tokens_own.go.\n")
    w.append("\n")
    w.append("package sweep\n\n")
    w.append("// tokenRules are the fixed-prefix rules of Betterleaks %s, in the\n" % TAG)
    w.append("// order of its rule file.\n")
    w.append("var tokenRules = [...]tokenRule{\n")
    for rule in kept:
        kws = ", ".join(json.dumps(k.lower()) for k in rule["keywords"])
        w.append("\t{%s, []string{%s}, %d, %s},\n" % (
            json.dumps(rule["id"]), kws, rule.get("secretGroup", 0), go_string(rule["regex"])))
    w.append("}\n")
    with open(OUT_GO, "w", encoding="utf-8") as f:
        f.write("".join(w))
    subprocess.run(["gofmt", "-w", OUT_GO], check=True)


if __name__ == "__main__":
    main()
