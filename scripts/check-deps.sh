#!/bin/sh
# Fails when the tool, with all libraries in it, contains a package of a
# fixed list. These packages can open a connection or a database, load a
# plugin, or start a program. The script does not find code that does
# this in another way, such as through syscall or os.StartProcess.
# Usage: scripts/check-deps.sh            checks the tool on each target
#        scripts/check-deps.sh --targets  prints the targets, one per line
set -eu

# The systems and CPUs of the release.
targets='darwin/amd64 darwin/arm64 linux/amd64 linux/arm64'

# net/netip and net/url are not on the list: they only read text.
forbidden='net net/http crypto/tls os/exec database/sql plugin'

fail() {
	echo "check-deps: $1" >&2
	exit 1
}

case ${1-} in
'') ;;
--targets)
	for target in $targets; do
		echo "$target"
	done
	exit
	;;
*) fail "unknown argument: $1" ;;
esac

CDPATH='' cd -- "$(dirname -- "$0")/.."

# imports_on <target> <cgo> prints each package of the tool, followed by
# the packages that it imports. <cgo> is 0 or 1. The release builds have
# cgo off, but "go install" can have it on, and a file can belong to
# only one of the two.
imports_on() {
	GOOS=${1%/*} GOARCH=${1#*/} CGO_ENABLED=$2 go list -deps \
		-f '{{.ImportPath}} {{join .Imports " "}}' ./cmd/wanonymizer
}

# find_forbidden reads that list and prints one line for each forbidden
# package: the packages that lead to it, up to the tool. When several
# packages import it, the line names one of them.
find_forbidden() {
	awk -v forbidden="$forbidden" '
		{ for (i = 2; i <= NF; i++) importer[$i] = $1 }
		END {
			n = split(forbidden, names, " ")
			for (i = 1; i <= n; i++) {
				if (!(names[i] in importer)) continue
				line = names[i]
				link = " is imported by "
				for (p = names[i]; p in importer; p = importer[p]) {
					line = line link importer[p]
					link = ", which is imported by "
				}
				print line
			}
		}'
}

status=0
for target in $targets; do
	for cgo in 0 1; do
		build="$target with CGO_ENABLED=$cgo"
		imports=$(imports_on "$target" "$cgo") ||
			fail "cannot list the packages of the tool on $build"
		found=$(printf '%s\n' "$imports" | find_forbidden)
		if [ -n "$found" ]; then
			printf 'forbidden on %s:\n%s\n' "$build" "$found" >&2
			status=1
		fi
	done
done
exit "$status"
