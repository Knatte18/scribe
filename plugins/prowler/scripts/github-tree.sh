#!/usr/bin/env bash
# github-tree.sh lists the files on the default branch of a GitHub repository, or those under one directory.
#
# Usage: github-tree.sh [--children] [--max-entries N] <owner/repo> [path]
#
#   --children       list only the directory's own entries, with a slash after each subdirectory
#   --max-entries N  fail when the list passes N entries, 1000 by default; 0 sets no limit
#
# Flags come before the repository's name, and every argument after "--" is a positional.
# Stdout carries one path per line, from the repository's root, and every message goes to stderr.
# Submodules are left out.
# A run that fails prints nothing on stdout, so a partial list never passes for a complete one.
# The exit code is 2 for wrong usage and 1 for any other failure, and nothing is retried.
set -u

# die prints a message to stderr and exits 1.
die() {
    echo "$1" >&2
    exit 1
}

# usage prints the usage line to stderr and exits 2.
usage() {
    echo "github-tree: usage: github-tree.sh [--children] [--max-entries N] <owner/repo> [path]" >&2
    exit 2
}

if ! command -v gh >/dev/null 2>&1; then
    die "github-tree: gh not found on PATH — install the GitHub CLI and authenticate it (gh auth login)"
fi

CHILDREN=0
MAX_ENTRIES=1000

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
    --children)
        [ "${#args[@]}" -eq 0 ] || usage
        CHILDREN=1
        shift
        ;;
    --max-entries)
        [ "${#args[@]}" -eq 0 ] || usage
        [ "$#" -ge 2 ] || usage
        MAX_ENTRIES="$2"
        shift 2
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

case "$MAX_ENTRIES" in
'' | *[!0-9]*) usage ;;
esac

# Bash reads a number with a leading zero as octal unless told otherwise.
MAX_ENTRIES=$((10#$MAX_ENTRIES))

[ "${#args[@]}" -ge 1 ] && [ "${#args[@]}" -le 2 ] || usage

REPO="${args[0]}"
path="${args[1]:-}"

if ! [[ "$REPO" =~ ^[A-Za-z0-9._-]+/[A-Za-z0-9._-]+$ ]]; then
    die "github-tree: '$REPO' is not a valid <owner>/<repo> reference"
fi

while [[ "$path" == /* ]]; do path="${path#/}"; done
while [[ "$path" == */ ]]; do path="${path%/}"; done

# A regular expression would not do for this check: in a UTF-8 locale its A-Z range also matches letters such as 'ï'.
offending="${path//[A-Za-z0-9._\/-]/}"
if [ -n "$offending" ]; then
    die "github-tree: path '$path' contains unsupported character(s) '$offending' — only [A-Za-z0-9._/-] is accepted"
fi

if [ -z "$path" ]; then
    BASE_REF="HEAD"
    PREFIX=""
else
    BASE_REF="HEAD:$path"
    PREFIX="$path/"
fi

# TREE_JQ_EXPR turns a tree response into one line with the truncation flag,
# followed by one line per entry: its type, sha and path, separated by tabs.
# An entry whose path holds a tab or a line break becomes a "#badpath" line instead.
TREE_JQ_EXPR='"#trunc\t" + (.truncated|tostring), (.tree[] | if (.path|test("[\t\n]")) then "#badpath\t" + (.path|@json) else .type + "\t" + .sha + "\t" + .path end)'

# die_with_api_error ends the run with a message for a failed gh call.
# Its arguments are the endpoint, the kind of tree, "root" or "child", the call's exit status and the response.
die_with_api_error() {
    local endpoint="$1" kind="$2" status="$3" response="$4" http_status=""

    if [[ "$response" =~ \"status\"[[:space:]]*:[[:space:]]*\"?([0-9]{3})\"? ]]; then
        http_status="${BASH_REMATCH[1]}"
    fi

    if [ "$http_status" = "401" ]; then
        die "github-tree: repos/$REPO — not authenticated (HTTP 401); run 'gh auth login'"
    elif [ "$http_status" = "403" ]; then
        die "github-tree: repos/$REPO — rate limited or access denied (HTTP 403)"
    elif { [ "$http_status" = "404" ] || [ "$http_status" = "409" ]; } && [ "$kind" = "root" ] && [ -z "$path" ]; then
        die "github-tree: repos/$REPO — not found, may not be accessible with this token, or has no commits yet (HTTP $http_status)"
    elif [ "$http_status" = "404" ] && [ "$kind" = "root" ] && [ -n "$path" ]; then
        die "github-tree: repos/$REPO — path '$path' not found (HTTP 404)"
    elif [ "$http_status" = "422" ]; then
        die "github-tree: repos/$REPO — path '$path' is not a directory (HTTP 422)"
    else
        die "github-tree: gh api $endpoint failed (exit $status): ${response//$'\n'/ }"
    fi
}

# fetch_tree reads one tree from GitHub.
# Its arguments are the endpoint, and the kind of tree: "root" for the one the caller asked for, "child" for one below.
# It sets FETCH_TRUNCATED to "true" or "false", and FETCH_ENTRIES to the entries as "type<TAB>sha<TAB>path".
fetch_tree() {
    local endpoint="$1" kind="$2" response status

    response="$(gh api "$endpoint" --jq "$TREE_JQ_EXPR" 2>/dev/null)"
    status=$?
    [ "$status" -eq 0 ] || die_with_api_error "$endpoint" "$kind" "$status" "$response"

    FETCH_TRUNCATED=""
    FETCH_ENTRIES=()
    local line seen_header=0

    # A pipeline would run the loop in a subshell, where die could not end the run.
    while IFS= read -r line; do
        [ -z "$line" ] && continue
        if [ "$seen_header" -eq 0 ]; then
            FETCH_TRUNCATED="${line#*$'\t'}"
            seen_header=1
            continue
        fi
        case "$line" in
        $'#badpath\t'*)
            die "github-tree: repos/$REPO — refusing to list: a path contains a tab or newline (${line#$'#badpath\t'}), which the one-path-per-line output cannot represent"
            ;;
        esac
        FETCH_ENTRIES+=("$line")
    done <<<"$response"
}

# fetch_tree_level reads the entries directly under one tree.
# Its arguments are the ref of the tree, and the kind of tree:
# "root" for the one the caller asked for, "child" for one below.
# It sets FETCH_ENTRIES.
fetch_tree_level() {
    local ref="$1" kind="$2"

    fetch_tree "repos/$REPO/git/trees/$ref" "$kind"
    if [ "$FETCH_TRUNCATED" = "true" ]; then
        die "github-tree: repos/$REPO — the non-recursive listing of '$ref' is itself truncated; this repository has a directory too large for the GitHub tree API"
    fi
}

# split_entry sets ENTRY_TYPE, ENTRY_SHA and ENTRY_PATH from one line of FETCH_ENTRIES.
split_entry() {
    local rest="${1#*$'\t'}"
    ENTRY_TYPE="${1%%$'\t'*}"
    ENTRY_SHA="${rest%%$'\t'*}"
    ENTRY_PATH="${rest#*$'\t'}"
}

OUTPUT=()

# add_to_output adds one path to OUTPUT, and ends the run when that passes the limit.
add_to_output() {
    OUTPUT+=("$1")
    if [ "$MAX_ENTRIES" -ne 0 ] && [ "${#OUTPUT[@]}" -gt "$MAX_ENTRIES" ]; then
        if [ "$CHILDREN" -eq 1 ]; then
            die "github-tree: repos/$REPO — listing exceeds $MAX_ENTRIES entries; scope to a subdirectory or raise --max-entries"
        else
            die "github-tree: repos/$REPO — listing exceeds $MAX_ENTRIES entries; scope to a subdirectory, use --children, or raise --max-entries"
        fi
    fi
}

# list_children adds the entries directly under the requested directory to OUTPUT.
list_children() {
    local entry

    fetch_tree_level "$BASE_REF" "root"
    # Bash before 4.4 treats an empty array as unset, which set -u makes an error.
    [ "${#FETCH_ENTRIES[@]}" -gt 0 ] || return 0
    for entry in "${FETCH_ENTRIES[@]}"; do
        split_entry "$entry"
        case "$ENTRY_TYPE" in
        blob) add_to_output "$PREFIX$ENTRY_PATH" ;;
        tree) add_to_output "$PREFIX$ENTRY_PATH/" ;;
        esac
    done
}

# list_files adds every file under the requested directory to OUTPUT, a directory's own files before those below it
# wherever GitHub cannot return the whole tree at once.
list_files() {
    # Each item in the queue is a mode, a ref, a path prefix and a kind, separated by tabs.
    # The mode is "recursive" for a whole tree and "level" for its direct entries.
    local queue=("recursive"$'\t'"$BASE_REF"$'\t'"$PREFIX"$'\t'"root")
    local head=0 rest mode ref prefix kind entry

    while [ "$head" -lt "${#queue[@]}" ]; do
        # The prefix may be empty, and read would skip an empty field between tabs.
        rest="${queue[$head]}"
        head=$((head + 1))
        mode="${rest%%$'\t'*}"
        rest="${rest#*$'\t'}"
        ref="${rest%%$'\t'*}"
        rest="${rest#*$'\t'}"
        prefix="${rest%%$'\t'*}"
        kind="${rest#*$'\t'}"

        if [ "$mode" = "recursive" ]; then
            fetch_tree "repos/$REPO/git/trees/$ref?recursive=1" "$kind"
            if [ "$FETCH_TRUNCATED" = "true" ]; then
                queue+=("level"$'\t'"$ref"$'\t'"$prefix"$'\t'"$kind")
                continue
            fi
        else
            fetch_tree_level "$ref" "$kind"
        fi

        for entry in "${FETCH_ENTRIES[@]}"; do
            split_entry "$entry"
            # An entry of type commit is a submodule, whose files cannot be read through this repository.
            if [ "$ENTRY_TYPE" = "blob" ]; then
                add_to_output "$prefix$ENTRY_PATH"
            elif [ "$ENTRY_TYPE" = "tree" ] && [ "$mode" = "level" ]; then
                queue+=("recursive"$'\t'"$ENTRY_SHA"$'\t'"$prefix$ENTRY_PATH/"$'\t'"child")
            fi
        done
    done
}

if [ "$CHILDREN" -eq 1 ]; then
    list_children
else
    list_files
fi

# With no arguments, printf would still print an empty line.
if [ "${#OUTPUT[@]}" -gt 0 ]; then
    printf '%s\n' "${OUTPUT[@]}"
fi

exit 0
