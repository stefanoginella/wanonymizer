#!/bin/sh
# The speed floor of M-009 D-03: on the generator's phone-dense dump of
# about 1 GB, the binary of the working tree runs at least 4 times as
# fast as the binary of BASE_REF, as the median of 3 runs each, with a
# FILE input and -o, on all cores. It builds BASE_REF in a git worktree,
# generates the dump with scripts/gendump, runs the two binaries in
# turn, prints both medians in MiB/s and their ratio, and exits 1 when
# the ratio is below 4. make check and CI do not run it (D-03).
#
# Usage: scripts/speed-floor.sh BASE_REF
#
# The environment can change the dump, to measure another mix:
#   WANONYMIZER_SPEED_FLOOR_MIX   the mix of scripts/gendump (phone-dense)
#   WANONYMIZER_SPEED_FLOOR_SIZE  its size (1GiB)
#   WANONYMIZER_SPEED_FLOOR_SEED  its seed (1)
#
# Its files (the worktree, the binaries, the dump, the output) live in a
# folder of .specstral/.local/tmp/, removed on exit. Each run has a
# temporary HOME and XDG folders of its own, so no run reads or writes
# the user's home.
set -eu

floor=4
runs=3

if [ "$#" -ne 1 ] || [ -z "$1" ]; then
	echo "usage: scripts/speed-floor.sh BASE_REF" >&2
	exit 2
fi
base_ref=$1

# measure runs each binary through env, so time must be a program on
# the PATH, not the shell's keyword: /usr/bin/time on macOS, the time
# package on Debian and Ubuntu.
if ! env time -p true >/dev/null 2>&1; then
	echo "speed-floor: needs a time program on the PATH (/usr/bin/time; on Debian and Ubuntu, the time package)" >&2
	exit 2
fi

mix=${WANONYMIZER_SPEED_FLOOR_MIX:-phone-dense}
size=${WANONYMIZER_SPEED_FLOOR_SIZE:-1GiB}
seed=${WANONYMIZER_SPEED_FLOOR_SEED:-1}

cd "$(dirname "$0")/.."

if ! base_commit=$(git rev-parse --verify --quiet "$base_ref^{commit}"); then
	echo "speed-floor: $base_ref names no commit" >&2
	exit 2
fi

mkdir -p .specstral/.local/tmp
tmp=$(mktemp -d "$PWD/.specstral/.local/tmp/speed-floor.XXXXXX")
cleanup() {
	if [ -d "$tmp/base" ]; then
		git worktree remove --force "$tmp/base" >/dev/null 2>&1 || true
	fi
	rm -rf "$tmp"
	git worktree prune >/dev/null 2>&1 || true
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM HUP

# The run uses all cores (D-01), whatever the caller's environment says.
unset GOMAXPROCS

echo "==> base $base_ref ($base_commit) in a worktree"
git worktree add --quiet --detach "$tmp/base" "$base_commit"
(cd "$tmp/base" && go build -o "$tmp/wanonymizer-base" ./cmd/wanonymizer)

echo "==> working tree ($(git rev-parse HEAD), with its uncommitted changes)"
go build -o "$tmp/wanonymizer-head" ./cmd/wanonymizer
go build -o "$tmp/gendump" ./scripts/gendump

echo "==> gendump -size $size -mix $mix -seed $seed"
"$tmp/gendump" -size "$size" -mix "$mix" -seed "$seed" -o "$tmp/dump.sql"
bytes=$(wc -c <"$tmp/dump.sql" | tr -d ' ')
cores=$(getconf _NPROCESSORS_ONLN 2>/dev/null || echo unknown)
echo "dump: $bytes bytes; cores: $cores"

mkdir -p "$tmp/home/.config" "$tmp/home/.local/share" "$tmp/home/.local/state" "$tmp/home/.cache"

# measure BIN appends the MiB/s of one run of BIN to $tmp/BIN.speeds.
measure() {
	bin=$1
	rm -f "$tmp/out.sql"
	if ! env HOME="$tmp/home" XDG_CONFIG_HOME="$tmp/home/.config" XDG_DATA_HOME="$tmp/home/.local/share" \
		XDG_STATE_HOME="$tmp/home/.local/state" XDG_CACHE_HOME="$tmp/home/.cache" \
		time -p "$tmp/$bin" anonymize -o "$tmp/out.sql" "$tmp/dump.sql" 2>"$tmp/stderr.txt"; then
		echo "speed-floor: $bin anonymize failed:" >&2
		tail -n 5 "$tmp/stderr.txt" >&2
		exit 1
	fi
	secs=$(awk '$1 == "real" { s = $2 } END { print s }' "$tmp/stderr.txt")
	speed=$(awk -v b="$bytes" -v s="$secs" 'BEGIN { printf "%.2f", b / 1048576 / s }')
	echo "$bin: ${secs} s, $speed MiB/s"
	echo "$speed" >>"$tmp/$bin.speeds"
}

# median FILE prints the middle line of FILE's numbers.
median() {
	sort -n "$1" | sed -n "$((runs / 2 + 1))p"
}

# The binaries run in turn, so that a change of the machine's load or
# heat weighs on both alike.
i=0
while [ "$i" -lt "$runs" ]; do
	i=$((i + 1))
	echo "==> run $i of $runs"
	measure wanonymizer-base
	measure wanonymizer-head
done

base_speed=$(median "$tmp/wanonymizer-base.speeds")
head_speed=$(median "$tmp/wanonymizer-head.speeds")
ratio=$(awk -v h="$head_speed" -v b="$base_speed" 'BEGIN { printf "%.2f", h / b }')

echo "==> $mix, $bytes bytes, $cores cores, median of $runs runs"
echo "base $base_ref: $base_speed MiB/s"
echo "working tree: $head_speed MiB/s"
echo "ratio: $ratio (floor $floor)"

if awk -v r="$ratio" -v f="$floor" 'BEGIN { exit !(r < f) }'; then
	echo "speed-floor: the ratio $ratio is below $floor" >&2
	exit 1
fi
