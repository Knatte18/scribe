#!/usr/bin/env bash
# selftest.sh tests run.sh with real builds, in a temporary copy of the plugin.
#
# Two runs start at once while the lock of a killed build is in their way, and both must fetch a page.
# The page's address refuses connections, so no site is contacted.
# The exit code is 1 when a check fails.
set -u

PLUGIN_ROOT="$(cd "$(dirname "$0")/.." && pwd)"
COPY="$(mktemp -d)" || exit 1
trap 'rm -rf "$COPY"' EXIT
mkdir "$COPY/scripts"
cp "$PLUGIN_ROOT"/*.go "$PLUGIN_ROOT/go.mod" "$PLUGIN_ROOT/go.sum" "$COPY"
cp "$PLUGIN_ROOT/scripts/run.sh" "$COPY/scripts"
cd "$COPY" || exit 1

failures=0

# fail reports one failed check.
fail() {
    echo "FAIL: $1" >&2
    failures=$((failures + 1))
}

# check_run checks the exit status of a run, and that the file it wrote stdout to holds only the path of a fetched page.
check_run() {
    local status="$1" page
    page="$(cat "$2")"
    [ "$status" -eq 0 ] || fail "a run exited with $status"
    grep -q '^# Error fetching http://127.0.0.1:1/' "$page" || fail "stdout is not the path of a page: $page"
}

LOCK="bin/.build.lock"
mkdir -p "$LOCK"
echo "killed-build" >"$LOCK/owner"
touch -t 202001010000 "$LOCK"

bash scripts/run.sh http://127.0.0.1:1/ >first.out &
first=$!
bash scripts/run.sh http://127.0.0.1:1/ >second.out &
second=$!
wait "$first"
check_run "$?" first.out
wait "$second"
check_run "$?" second.out
[ ! -e "$LOCK" ] || fail "the build lock is still there"

if [ "$failures" -gt 0 ]; then
    exit 1
fi
echo "PASS"
