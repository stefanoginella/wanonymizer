# internal/phonenumbers: the upstream record

This folder is a copy of `github.com/nyaruka/phonenumbers/v2`, the Go
port of libphonenumber, made from the module as the Go module proxy
serves it (`go mod download github.com/nyaruka/phonenumbers/v2@v2.1.0`,
upstream commit b3219ebc597ed510f94b74fa3f399f499c13b148). The binary
runs on this copy, and the published module stays in `go.mod` only for
the differential test (I-001 D-14, D-20). Its license is `LICENSE`, and
`THIRD_PARTY_NOTICES` at the root holds it with the changes below.

The lines that start with `base:` and `change:` are the record, in the
format that `scripts/phonenumbers_copy_test.go` (`upstreamRecord`)
defines and that the upstream-watch workflow reads. Every other line
is prose.

base: v2.1.0

## Not copied

- `go.mod` and `go.sum`: the copy is a package of this module.
- `carrier/`, `geocoding/`, `timezone/`, and `cmd/`: the sweep does not
  use them.
- `.github/`, `.claude/`, `.gitignore`, and the Markdown files.

## Adaptations

These make the copy build and live next to the published module; they
change no behavior.

- Import paths: every `github.com/nyaruka/phonenumbers/v2` import of
  the Go files is `github.com/stefanoginella/wanonymizer/internal/phonenumbers`.
- Protocol buffers: `phonenumber.proto` and `phonemetadata.proto` are in
  the proto package `wanonymizer.phonenumbers` (upstream:
  `phonenumbers`), both set `go_package`, and the files register by
  their path in this repository, so a binary that links the copy and
  the published module does not panic at init. `phonenumber.pb.go` and
  `metadata/phonemetadata.pb.go` are generated again from the repository
  root with protoc 35.0 and protoc-gen-go v1.36.11 (the versions of
  upstream's `metadata/phonemetadata.pb.go`):

      protoc -I . --go_out=. \
        --go_opt=module=github.com/stefanoginella/wanonymizer \
        internal/phonenumbers/phonenumber.proto \
        internal/phonenumbers/phonemetadata.proto

  The Go API is upstream's, except the names of the generated file
  descriptors (`File_internal_phonenumbers_phonenumber_proto` for
  `File_phonenumber_proto`, and so for `phonemetadata`).

## Carried changes

Each change that the copy carries beyond the base is a `change:` line
here, made in its own commit.

change: https://github.com/nyaruka/phonenumbers/pull/286 open bc24c029ef2eae468d6913865a364be51c2ea68a Look up anchored regexes without building the pattern string
change: https://github.com/nyaruka/phonenumbers/pull/287 open e22a37880ae4aa159e56c584f9681c5aa23583f2 Add FindNumbersInRegions to scan candidates once for many regions
change: ours - 951a13de225daab0558c4bda62cdceb636b6c2dd Skip the extension regex when it cannot match

- #286, at upstream head 360dabd0a99a5f76d354554b29dd9a5487bfcd73:
  `regexcache.ForFullMatch` and `ForPrefixMatch` look up anchored
  patterns without building their string.
- #287, at upstream head e71e3a3efe0f3caa7be293b8df659097db58f4a7:
  `FindNumbersInRegions` yields each region's matches in turn and
  scans the candidates of a text once for all regions.
- Ours: `maybeStripExtension` skips `extnPattern` when the number holds
  no rune that a match of it needs (the proof is in the comment of
  `extnPatternCannotMatch` in `phonenumberutil.go`). It went upstream
  as https://github.com/nyaruka/phonenumbers/pull/291 (opened
  2026-12-07). Its record line stays `ours` until the copy's tests
  accept a pull-request URL for it, so the weekly watch does not
  follow #291; a merge reaches it with upstream's next release.
