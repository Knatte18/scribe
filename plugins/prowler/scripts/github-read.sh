#!/usr/bin/env bash
# github-read.sh prints one file from the default branch of a GitHub repository.
#
# Usage: github-read.sh <owner/repo> <path>
#
# Stdout carries the file's bytes unchanged, and every message goes to stderr.
# A run that fails prints nothing on stdout.
# The exit code is 2 for wrong usage and 1 for any other failure, and nothing is retried.
# It needs gh, and is faster for a file in a public repository when curl is installed.
set -u

# die prints a message to stderr and exits 1.
die() {
    echo "$1" >&2
    exit 1
}

# usage prints the usage line to stderr and exits 2.
usage() {
    echo "github-read: usage: github-read.sh <owner/repo> <path>" >&2
    exit 2
}

if ! command -v gh >/dev/null 2>&1; then
    die "github-read: gh not found on PATH — install the GitHub CLI and authenticate it (gh auth login)"
fi

# Every argument after "--" is a positional, also one that begins with two dashes.
args=()
terminated=0
while [ "$#" -gt 0 ]; do
    if [ "$terminated" -eq 1 ]; then
        args+=("$1")
        shift
        continue
    fi
    case "$1" in
    --)
        terminated=1
        shift
        ;;
    --*)
        usage
        ;;
    *)
        args+=("$1")
        shift
        ;;
    esac
done

[ "${#args[@]}" -eq 2 ] || usage

REPO="${args[0]}"
path="${args[1]}"

if ! [[ "$REPO" =~ ^[A-Za-z0-9._-]+/[A-Za-z0-9._-]+$ ]]; then
    die "github-read: '$REPO' is not a valid <owner>/<repo> reference"
fi

while [[ "$path" == /* ]]; do path="${path#/}"; done
while [[ "$path" == */ ]]; do path="${path%/}"; done

[ -n "$path" ] || usage

# The accepted characters need no encoding in a URL.
# A regular expression would not do for this check: in a UTF-8 locale its A-Z range also matches letters such as 'ï'.
offending="${path//[A-Za-z0-9._\/-]/}"
if [ -n "$offending" ]; then
    die "github-read: path '$path' contains unsupported character(s) '$offending' — only [A-Za-z0-9._/-] is accepted"
fi

BODY_FILE="$(mktemp)"
STDERR_FILE="$(mktemp)"
trap 'rm -f "$BODY_FILE" "$STDERR_FILE"' EXIT

# The raw host answers faster than the API, but only for public repositories.
if command -v curl >/dev/null 2>&1; then
    # Without -f, curl exits 0 for a missing file and writes the error page as its content.
    # The body goes to a file because a connection may break halfway,
    # and because a shell variable would lose NUL bytes and trailing newlines.
    if curl -s -f -L --connect-timeout 5 --max-time 30 -o "$BODY_FILE" "https://raw.githubusercontent.com/$REPO/HEAD/$path"; then
        cat "$BODY_FILE"
        exit 0
    fi
fi

ENDPOINT="repos/$REPO/contents/$path"

# die_with_api_error ends the run with a message for the failed gh call that wrote BODY_FILE and STDERR_FILE.
# Its argument is the call's exit status.
die_with_api_error() {
    local status="$1" body http_status=""

    body="$(cat "$BODY_FILE" 2>/dev/null)"
    # GitHub answers an error with a JSON body whatever media type was asked for, and gh writes that body to stdout.
    # The body is part of GitHub's API, while the text gh prints may change with any release.
    if [[ "$body" =~ \"status\"[[:space:]]*:[[:space:]]*\"?([0-9]{3})\"? ]]; then
        http_status="${BASH_REMATCH[1]}"
    elif [[ "$(cat "$STDERR_FILE" 2>/dev/null)" =~ \(HTTP\ ([0-9]{3})\) ]]; then
        http_status="${BASH_REMATCH[1]}"
    fi

    case "$http_status" in
    401) die "github-read: repos/$REPO — not authenticated (HTTP 401); run 'gh auth login'" ;;
    403) die "github-read: repos/$REPO — rate limited or access denied (HTTP 403)" ;;
    404) die "github-read: repos/$REPO — path '$path' not found (HTTP 404)" ;;
    *) die "github-read: gh api $ENDPOINT failed (exit $status): ${body//$'\n'/ }" ;;
    esac
}

# GitHub answers for a directory with status 200 and a JSON listing, which would pass for the file's content.
# This request fails for a file above about one megabyte, which the API does not return as JSON.
gh api "$ENDPOINT" --jq 'if type=="array" then "dir" else .type end' >"$BODY_FILE" 2>"$STDERR_FILE"
status=$?
[ "$status" -eq 0 ] || die_with_api_error "$status"

entry_type="$(cat "$BODY_FILE")"
case "$entry_type" in
file) ;;
dir) die "github-read: repos/$REPO — '$path' is a directory, not a file; use github-tree.sh --children to list its entries" ;;
*) die "github-read: repos/$REPO — '$path' is a $entry_type, not a file; use github-tree.sh --children to list its entries" ;;
esac

gh api "$ENDPOINT" -H "Accept: application/vnd.github.raw" >"$BODY_FILE" 2>"$STDERR_FILE"
status=$?
[ "$status" -eq 0 ] || die_with_api_error "$status"

cat "$BODY_FILE"
exit 0
