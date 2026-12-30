#!/bin/sh
# Installs the pinned check tools into bin/ at the repository root.
# Usage: scripts/install-tools.sh
set -eu

# To update a tool, change its version here and its four lines in
# checksums.
golangci_lint_version=2.16.0
goreleaser_version=2.20.7
actionlint_version=1.7.12
zizmor_version=1.34.0

# The SHA-256 values are kept here, not downloaded: a checksum file from
# the same page could change together with a changed download.
checksums() {
	cat <<'EOF'
7710ab59de86192b35ec8426689c2f872a76ee4bd9bb32d1b5250a46bcdbe073  golangci-lint-2.16.0-darwin-amd64.tar.gz
8f3104e0d219eab74e020263cc3b7a19f5b8868bbf4778ccce2eaaa86bfe5bcf  golangci-lint-2.16.0-darwin-arm64.tar.gz
9bb2f6f4a1d527a30f4dbf185efcb6435e86578f3bef62eb0a476467ca15e758  golangci-lint-2.16.0-linux-amd64.tar.gz
528fd13315d32c624407cbd1f8e0193cbb469c3911ff5c998fbc5a40091e1066  golangci-lint-2.16.0-linux-arm64.tar.gz
fa7a72b3d16ecedace04b1dbdf0a339ea75c817eb036b3701e4476a0c67b8942  goreleaser_Darwin_x86_64.tar.gz
30d38311cc19305a727cba6f2ead250202d9e8842b26ff84d73b4a047e0d62fe  goreleaser_Darwin_arm64.tar.gz
64e922d54505a8ac65e01b8d494833092c28310c49f4601a41a9d5bc7cda8553  goreleaser_Linux_x86_64.tar.gz
afd3adc9721a82a754d79bb0f5e9c985dd763e76b08fa055fcca4e3630585672  goreleaser_Linux_arm64.tar.gz
5b44c3bc2255115c9b69e30efc0fecdf498fdb63c5d58e17084fd5f16324c644  actionlint_1.7.12_darwin_amd64.tar.gz
aba9ced2dee8d27fecca3dc7feb1a7f9a52caefa1eb46f3271ea66b6e0e6953f  actionlint_1.7.12_darwin_arm64.tar.gz
8aca8db96f1b94770f1b0d72b6dddcb1ebb8123cb3712530b08cc387b349a3d8  actionlint_1.7.12_linux_amd64.tar.gz
325e971b6ba9bfa504672e29be93c24981eeb1c07576d730e9f7c8805afff0c6  actionlint_1.7.12_linux_arm64.tar.gz
ac98b6446bc3bf7d47f977414ffb2f4a61f870bfcd6dc264a859f96b958923e0  zizmor-x86_64-apple-darwin.tar.gz
11900d0d5422481b8991367e94ae4951f351060948e3ba8cd5d7436c6bc8ae0d  zizmor-aarch64-apple-darwin.tar.gz
00033f081cb32597a3b65c1eb127d463fa2ea3a568ff3f0c0a0b7eeb4c0fed50  zizmor-x86_64-unknown-linux-gnu.tar.gz
c150b694fae62a0e7f543dfac0ddb3d2662a2016d3948e5fb7c15ac28212f75f  zizmor-aarch64-unknown-linux-gnu.tar.gz
EOF
}

fail() {
	echo "install-tools: $1" >&2
	exit 1
}

# goreleaser and zizmor name the system and the CPU in their own way.
case $(uname -s) in
Darwin) os=darwin goreleaser_os=Darwin zizmor_os=apple-darwin ;;
Linux) os=linux goreleaser_os=Linux zizmor_os=unknown-linux-gnu ;;
*) fail "no tools for the system $(uname -s)" ;;
esac
case $(uname -m) in
arm64 | aarch64) arch=arm64 goreleaser_arch=arm64 zizmor_arch=aarch64 ;;
x86_64 | amd64) arch=amd64 goreleaser_arch=x86_64 zizmor_arch=x86_64 ;;
*) fail "no tools for the CPU $(uname -m)" ;;
esac

# macOS has shasum, and most Linux systems have sha256sum.
sha256() {
	if command -v sha256sum >/dev/null 2>&1; then
		sha256sum "$1"
	else
		shasum -a 256 "$1"
	fi | awk '{ print $1 }'
}

# install_tool <tool> <version> <repository> <file> <path in the file>
install_tool() {
	want=$(checksums | awk -v file="$4" '$2 == file { print $1 }')
	[ -n "$want" ] || fail "no checksum for $4, $1 is not installed"
	curl --fail --silent --show-error --location --proto '=https' \
		--retry 3 --output "$work/$4" \
		"https://github.com/$3/releases/download/v$2/$4" ||
		fail "cannot download $4, $1 is not installed"
	got=$(sha256 "$work/$4")
	[ "$got" = "$want" ] ||
		fail "wrong checksum for $4, $1 is not installed: got $got, want $want"
	tar -xzf "$work/$4" -C "$work" "$5"
	install -m 0755 "$work/$5" "$bin/$1"
	echo "installed $1 $2"
}

root=$(CDPATH='' cd -- "$(dirname -- "$0")/.." && pwd)
bin=$root/bin
work=$(mktemp -d "${TMPDIR:-/tmp}/install-tools.XXXXXX")
trap 'rm -rf "$work"' EXIT

# The old copies go first, so that after an error bin/ holds only tools
# that this run has checked.
mkdir -p "$bin"
rm -f "$bin/golangci-lint" "$bin/goreleaser" "$bin/actionlint" "$bin/zizmor"

name=golangci-lint-$golangci_lint_version-$os-$arch
install_tool golangci-lint "$golangci_lint_version" golangci/golangci-lint \
	"$name.tar.gz" "$name/golangci-lint"
install_tool goreleaser "$goreleaser_version" goreleaser/goreleaser \
	"goreleaser_${goreleaser_os}_$goreleaser_arch.tar.gz" goreleaser
install_tool actionlint "$actionlint_version" rhysd/actionlint \
	"actionlint_${actionlint_version}_${os}_$arch.tar.gz" actionlint
install_tool zizmor "$zizmor_version" zizmorcore/zizmor \
	"zizmor-$zizmor_arch-$zizmor_os.tar.gz" zizmor
