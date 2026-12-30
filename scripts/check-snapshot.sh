#!/bin/sh
# Checks the files that the release dry run wrote to dist/: the archives
# and their content, the checksum file, the version that the program
# prints, and the Homebrew recipe.
# Usage: make snapshot
set -eu
export LC_ALL=C

fail() {
	echo "check-snapshot: $1" >&2
	exit 1
}

# same <problem> <got> <want> fails when the two texts differ.
same() {
	[ "$2" = "$3" ] || fail "$1
got:
$2
want:
$3"
}

# macOS has shasum, and most Linux systems have sha256sum.
verify_sums() {
	if command -v sha256sum >/dev/null 2>&1; then
		sha256sum -c "$1"
	else
		shasum -a 256 -c "$1"
	fi
}

root=$(CDPATH='' cd -- "$(dirname -- "$0")/.." && pwd)
cd "$root/dist"

version=$(sed -n 's/.*"version": *"\([^"]*\)".*/\1/p' metadata.json)
[ -n "$version" ] || fail 'dist/metadata.json has no version'

# The checksum file lists every file that a release publishes, so this
# also finds a target that the release has and the no-network check not.
targets=$(sh "$root/scripts/check-deps.sh" --targets)
archives=$(for target in $targets; do
	echo "wanonymizer_${version}_${target%/*}_${target#*/}.tar.gz"
done | sort)
same 'the release files are not those of the targets in scripts/check-deps.sh' \
	"$(awk '{ print $2 }' checksums.txt | sort)" "$archives"
verify_sums checksums.txt || fail 'dist/checksums.txt does not match the files'

for archive in $archives; do
	same "wrong files in $archive" "$(tar -tzf "$archive" | sort)" \
		'LICENSE
README.md
wanonymizer'
done

work=$(mktemp -d "${TMPDIR:-/tmp}/check-snapshot.XXXXXX")
trap 'rm -rf "$work"' EXIT
host=$(go env GOHOSTOS)_$(go env GOHOSTARCH)
tar -xzf "wanonymizer_${version}_$host.tar.gz" -C "$work" wanonymizer
printed=$("$work/wanonymizer" --version) || fail "the program for $host fails"
same "wrong version of the program for $host" \
	"$printed" "wanonymizer $version"

recipe=homebrew/Casks/wanonymizer.rb
while read -r sum archive; do
	grep -qF "$sum" "$recipe" ||
		fail "the Homebrew recipe dist/$recipe does not have $archive"
done <checksums.txt

echo "the release files are complete, and the program prints: $printed"
