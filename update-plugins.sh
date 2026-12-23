#!/usr/bin/env bash
# update-plugins.sh puts this repository's plugins into use on this machine.
# It mirrors each one into the cache directory Claude Code installed it in, and skips a plugin that is not installed.
# It leaves out a plugin's top-level bin/ and deletes the installed one, so that the next run there builds the new source.
# It runs from any directory, and needs jq and rsync.
set -euo pipefail

# A change here belongs in update-plugins.ps1 too.

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
manifest="$repo_root/.claude-plugin/marketplace.json"
installed="$HOME/.claude/plugins/installed_plugins.json"
marketplace="$(jq -r '.name' "$manifest")"

jq -c '.plugins[]' "$manifest" | while read -r plugin; do
    name="$(jq -r '.name' <<<"$plugin")"
    source_dir="$repo_root/$(jq -r '.source' <<<"$plugin")"
    key="$name@$marketplace"
    target="$(jq -r --arg k "$key" '.plugins[$k][0].installPath // empty' "$installed" 2>/dev/null || true)"

    if [[ -z "$target" || ! -d "$target" ]]; then
        echo "Skipped (not installed): $key -- run 'claude plugin install $key' first."
        continue
    fi

    # `claude plugin update` skips a plugin whose version is unchanged.
    # The leading slash keeps a bin/ deeper down, such as one in test data, in the copy.
    rsync -a --delete --delete-excluded --exclude=/bin/ "$source_dir/" "$target/"
    echo "Synced: $key -> $target"
done

echo ""
echo "Done. Run /reload-plugins in open sessions; new sessions load it on start."
