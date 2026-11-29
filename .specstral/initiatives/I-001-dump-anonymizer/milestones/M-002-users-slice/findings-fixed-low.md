# M-002 fixed Low findings

The fixed Low rows of the `## Findings` table of [report.md](report.md), moved here to keep the record under its size cap.

| ID | Severity | Confidence | Pre-existing | Lens | Location | Text | Result |
|---|---|---|---|---|---|---|---|
| F-23 | Low | medium | no | data/API contract | internal/pseudo/pseudo.go:191 | contract-undocumented: the login memo seeds the name | fixed in 095abb2 (D-22) |
| F-25 | Low | high | no | documentation quality | README.md:129 | doc-missing: the stop list is incomplete | fixed in c02f71a |
| F-26 | Low | medium | no | documentation quality | README.md:131 | doc-missing: a dump cut between statements is not caught | fixed in c02f71a |
| F-27 | Low | medium | no | documentation quality | cmd/wanonymizer/main.go:32 | doc-wrong: the help says it replaces "the personal data" | fixed in c02f71a |
| F-28 | Low | medium | no | documentation quality | README.md:39 | doc-unclear: --version works only before the command | fixed in c02f71a |
| F-29 | Low | low | no | documentation quality | README.md:54 | doc-wrong: the examples name the output safe.sql | fixed in c02f71a |
| F-30 | Low | low | no | security | internal/report/report.go:267 | injection: C1 controls pass into the text report | fixed in 9e9a23b |
| F-31 | Low | high | no | correctness | packs/packs_test.go:33 | wrong-result: the unknown-rule word is inside the column name | fixed in 154459c |
| F-32 | Low | high | no | test quality | internal/dump/reader_test.go:426 | missing-ac-test: the stop table never checks the reason | fixed in cedd40e |
| F-33 | Low | high | no | simplicity | packs/packs.go:62 | unneeded-code: Table.Suffix has no caller | fixed in 154459c |
| F-34 | Low | medium | no | simplicity | internal/dump/input.go:37 | duplicate-logic: two bufio buffers for plain input | fixed in 853f9cd |
| F-35 | Low | medium | no | security | internal/testutil/seeded.go:17 | insecure-default: nothing keeps testutil out of the binary | fixed in 154459c |
| F-36 | Low | high | no | performance | internal/anonymize/anonymize.go:451 | unbounded-read: a whole decode to test emptiness | fixed in 853f9cd |
| F-37 | Low | high | no | documentation quality | .specstral/architecture.md:29 | doc-wrong: the error forms are incomplete | fixed in 3d7ac03 |
| F-38 | Low | medium | no | documentation quality | .specstral/testing.md:22 | doc-wrong: the memory-test time | fixed in 3d7ac03 |
| F-39 | Low | high | no | documentation quality | .specstral/testing.md:28 | doc-wrong: "one fixture per input of D-06" | fixed in 3d7ac03 |
| F-40 | Low | medium | no | data/API contract | .specstral/architecture.md:58 | contract-undocumented: the JSON report's versioning | fixed in 3d7ac03 |
| F-41 | Low | medium | no | data/API contract | .specstral/architecture.md:28 | contract-undocumented: the pack format | fixed in 3d7ac03 |
| F-42 | Low | medium | no | test quality | .specstral/testing.md:24 | missing-ac-test: the fuzz targets run only by hand | fixed in 3d7ac03 (doc); fuzz in CI listed |
| F-43 | Low | medium | no | documentation quality | README.md:117 | doc-wrong: equal logins without D-19's exception | fixed in ae03057 |
| F-44 | Low | high | no | data/API contract | cmd/wanonymizer/failures_test.go:141 | contract-undocumented: the D-15 no-line form is not pinned | fixed in 70984a3 |
| F-45 | Low | high | no | data/API contract | cmd/wanonymizer/failures_test.go:217 | contract-undocumented: the D-14 comment line is not pinned | fixed in 70984a3 |
