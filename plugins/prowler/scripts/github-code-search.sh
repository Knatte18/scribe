#!/usr/bin/env bash
# github-code-search.sh runs one GitHub code search query across one or more repositories.
#
# Usage: github-code-search.sh <query> <owner/repo> [<owner/repo>...]
#
# Stdout carries one line per matching file, <owner>/<repo>, path and snippet separated by tabs.
# The snippet may be empty.
# Every other message goes to stderr.
# A run that fails prints nothing on stdout, so a partial result never passes for a complete one.
# The exit code is 2 for wrong usage and 1 for any other failure, and nothing is retried.
set -u

# die prints a message to stderr and exits 1.
die() {
    echo "$1" >&2
    exit 1
}

if ! command -v gh >/dev/null 2>&1; then
    die "github-code-search: gh not found on PATH — install the GitHub CLI and authenticate it (gh auth login)"
fi

if [ "$#" -lt 2 ]; then
    echo "github-code-search: usage: github-code-search.sh <query> <owner/repo> [<owner/repo>...]" >&2
    exit 2
fi

QUERY="$1"
shift

# GitHub answers a query that holds only a repo qualifier with files from that repository.
if [ -z "${QUERY//[[:space:]]/}" ]; then
    die "github-code-search: the query argument must not be empty or whitespace-only"
fi

# GitHub uses only the last repo: qualifier in a query, so one from the caller would be dropped silently.
case "$QUERY" in
*repo:*)
    die "github-code-search: the query must not contain 'repo:' — pass repo refs as positional arguments instead; if you need an explicit qualifier, use a raw 'gh api -X GET search/code -f q=...' call"
    ;;
esac

for ref in "$@"; do
    if ! [[ "$ref" =~ ^[A-Za-z0-9._-]+/[A-Za-z0-9._-]+$ ]]; then
        die "github-code-search: '$ref' is not a valid <owner>/<repo> reference"
    fi
done

# GitHub ignores letter case in a repository's name.
declare -A seen_refs
REFS=()
for ref in "$@"; do
    lowercase_ref="${ref,,}"
    if [ -z "${seen_refs[$lowercase_ref]:-}" ]; then
        seen_refs[$lowercase_ref]=1
        REFS+=("$ref")
    fi
done

# GitHub allows 10 code searches a minute, and each repository takes one.
if [ "${#REFS[@]}" -gt 10 ]; then
    die "github-code-search: too many distinct repos (${#REFS[@]}) — at most 10 distinct <owner>/<repo> refs per invocation; the code_search API bucket allows only 10 requests per minute"
fi

# SEARCH_JQ_EXPR turns a search response into one "#meta" line, with the total number of matches,
# the incomplete flag and the number of items returned, followed by one output line per item.
# An item whose name or path holds a tab or a line break becomes a "#badpath" line instead.
# A text match may be on the path, and its snippet is then the matched path rather than file content.
SEARCH_JQ_EXPR='"#meta\t" + (.total_count|tostring) + "\t" + (.incomplete_results|tostring) + "\t" + ((.items|length)|tostring), (.items[] | if ((.repository.full_name | test("[\t\n\r]")) or (.path | test("[\t\n\r]"))) then "#badpath\t" + ((.repository.full_name + "/" + .path) | @json) else .repository.full_name + "\t" + .path + "\t" + ((.text_matches // []) | (if length > 0 then (.[0].fragment // "") else "" end) | gsub("[\t\r\n]+"; " ") | .[0:200]) end)'

# extract_http_status sets HTTP_STATUS to the status in a GitHub JSON error body, or to nothing when it holds none.
extract_http_status() {
    local body="$1"
    HTTP_STATUS=""
    if [[ "$body" =~ \"status\"[[:space:]]*:[[:space:]]*\"?([0-9]{3})\"? ]]; then
        HTTP_STATUS="${BASH_REMATCH[1]}"
    fi
}

# require_repo ends the run unless the repository named by its argument can be read.
require_repo() {
    local ref="$1" response status

    response="$(gh api "repos/$ref" --jq '.full_name' 2>/dev/null)"
    status=$?
    [ "$status" -ne 0 ] || return 0

    extract_http_status "$response"
    case "$HTTP_STATUS" in
    401) die "github-code-search: repos/$ref — not authenticated (HTTP 401); run 'gh auth login'" ;;
    403) die "github-code-search: repos/$ref — access denied or rate limited (HTTP 403)" ;;
    404) die "github-code-search: repos/$ref — not found or not accessible with this token (HTTP 404)" ;;
    *) die "github-code-search: gh api repos/$ref failed (exit $status): ${response//$'\n'/ }" ;;
    esac
}

# search_repo adds the matches for QUERY in the repository named by its argument to OUTPUT.
# It prints a note to stderr when GitHub has more matches than it returned.
search_repo() {
    local ref="$1" response status

    # gh sends a POST as soon as a parameter is given with -f, and the search endpoint ignores a request body.
    response="$(gh api -X GET "search/code" -f "q=$QUERY repo:$ref" -f "per_page=100" -H "Accept: application/vnd.github.text-match+json" --jq "$SEARCH_JQ_EXPR" 2>/dev/null)"
    status=$?

    if [ "$status" -ne 0 ]; then
        extract_http_status "$response"
        if [ -n "$HTTP_STATUS" ]; then
            die "github-code-search: search/code repo:$ref — request failed (HTTP $HTTP_STATUS)"
        else
            die "github-code-search: gh api search/code repo:$ref failed (exit $status): ${response//$'\n'/ }"
        fi
    fi

    local line total="" incomplete="" item_count="" seen_header=0

    # A pipeline would run the loop in a subshell, where die could not end the run.
    while IFS= read -r line; do
        [ -z "$line" ] && continue
        if [ "$seen_header" -eq 0 ]; then
            IFS=$'\t' read -r _ total incomplete item_count <<<"$line"
            seen_header=1
            # GitHub sends a partial result with status 200, such as when a search times out.
            if [ "$incomplete" = "true" ]; then
                die "github-code-search: search/code repo:$ref — GitHub returned a partial result set (incomplete_results=true); re-run once results stabilize"
            fi
            continue
        fi
        case "$line" in
        $'#badpath\t'*)
            die "github-code-search: repos/$ref — refusing to emit a record for ${line#$'#badpath\t'}; the one-record-per-line output cannot represent an embedded tab or newline"
            ;;
        esac
        OUTPUT+=("$line")
    done <<<"$response"

    if [ -n "$total" ] && [ -n "$item_count" ] && [ "$total" -gt "$item_count" ]; then
        echo "github-code-search: repos/$ref — showing $item_count of $total matches (GitHub search results are capped); refine the query for full coverage" >&2
    fi
}

# GitHub answers a search in a repository that does not exist like one without matches.
# All are checked before the first search, since far fewer searches than other requests are allowed.
for ref in "${REFS[@]}"; do
    require_repo "$ref"
done

OUTPUT=()
for ref in "${REFS[@]}"; do
    search_repo "$ref"
done

# With no arguments, printf would still print an empty line.
if [ "${#OUTPUT[@]}" -gt 0 ]; then
    printf '%s\n' "${OUTPUT[@]}"
fi

exit 0
