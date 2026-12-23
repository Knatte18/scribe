#!/usr/bin/env bash
# run.sh runs prowler with the arguments it is given, and builds it first when there is no binary yet.
#
# Stdout carries only what prowler prints, and every message about the build goes to stderr.
# With PROWLER_BUILD_ONLY set to anything but an empty string, it stops when the binary is there.
# Several runs may start at once: one builds, and the others wait for it.
set -u

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
PLUGIN_ROOT="$SCRIPT_DIR/.."

BINARY="$PLUGIN_ROOT/bin/prowler"
case "$(uname -s)" in
    MINGW*|MSYS*|CYGWIN*) BINARY="$BINARY.exe" ;;
esac

LOCK="$PLUGIN_ROOT/bin/.build.lock"
LOCK_TOKEN="$$-$RANDOM"
LOCK_TIMEOUT_SECONDS=300

# release_own_lock removes the build lock if this process holds it.
release_own_lock() {
    if [ "$(cat "$LOCK/owner" 2>/dev/null)" = "$LOCK_TOKEN" ]; then
        rm -rf "$LOCK"
    fi
}

# finish_with_binary replaces this process with prowler, or exits 0 when only the build was asked for.
finish_with_binary() {
    # exec replaces the shell, so an EXIT trap would not run.
    release_own_lock
    if [ -n "${PROWLER_BUILD_ONLY:-}" ]; then
        exit 0
    fi
    exec "$BINARY" "$@"
}

if [ -s "$BINARY" ]; then
    finish_with_binary "$@"
fi

mkdir -p "$PLUGIN_ROOT/bin"

start_time=$(date +%s)
while true; do
    if mkdir "$LOCK" 2>/dev/null; then
        echo "$LOCK_TOKEN" > "$LOCK/owner"
        trap release_own_lock EXIT
        break
    fi

    if [ -s "$BINARY" ]; then
        finish_with_binary "$@"
    fi

    # A build that was killed leaves its lock behind.
    # GNU stat takes -c, and BSD stat takes -f.
    lock_mtime="$(stat -c %Y "$LOCK" 2>/dev/null || stat -f %m "$LOCK" 2>/dev/null)"
    now="$(date +%s)"
    if [ -n "$lock_mtime" ] && [ $((now - lock_mtime)) -gt "$LOCK_TIMEOUT_SECONDS" ]; then
        rm -rf "$LOCK"
        continue
    fi

    if [ $((now - start_time)) -ge "$LOCK_TIMEOUT_SECONDS" ]; then
        echo "prowler: timed out waiting for the build lock ($LOCK) — if no build is actually in progress, remove it manually: rm -rf $LOCK" >&2
        exit 1
    fi
    sleep 1
done

if ! command -v go >/dev/null 2>&1; then
    echo "prowler: Go toolchain not found — install Go or add it to PATH" >&2
    exit 1
fi

NEW_BINARY="$BINARY.tmp.$LOCK_TOKEN"
# go build finds its module from the working directory, not from the path it is given.
if ! (cd "$PLUGIN_ROOT" && go build -o "$NEW_BINARY" .) >&2; then
    echo "prowler: build failed — see the go build output above" >&2
    rm -f "$NEW_BINARY"
    exit 1
fi
# A rename is atomic, so another run never sees half a binary.
mv -f "$NEW_BINARY" "$BINARY"

finish_with_binary "$@"
