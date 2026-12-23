# update-plugins.ps1 puts this repository's plugins into use on this machine.
# It mirrors each one into the cache directory Claude Code installed it in, and skips a plugin that is not installed.
# It runs from any directory.
$ErrorActionPreference = 'Stop'

# A change here belongs in update-plugins.sh too.

$repoRoot = $PSScriptRoot
$manifest = Get-Content (Join-Path $repoRoot '.claude-plugin/marketplace.json') -Raw | ConvertFrom-Json
$installedPath = Join-Path $HOME '.claude/plugins/installed_plugins.json'
$installed = if (Test-Path $installedPath) { Get-Content $installedPath -Raw | ConvertFrom-Json } else { $null }

foreach ($plugin in $manifest.plugins) {
    $key = "$($plugin.name)@$($manifest.name)"
    $sourceDir = Join-Path $repoRoot $plugin.source
    $entry = if ($installed) { $installed.plugins.$key } else { $null }
    $target = if ($entry) { $entry[0].installPath } else { $null }

    if (-not $target -or -not (Test-Path $target)) {
        Write-Host "Skipped (not installed): $key -- run 'claude plugin install $key' first."
        continue
    }

    # `claude plugin update` skips a plugin whose version is unchanged.
    robocopy $sourceDir $target /MIR /NFL /NDL /NJH /NJS /NP | Out-Null
    # robocopy uses the exit codes below 8 for success.
    if ($LASTEXITCODE -ge 8) { throw "robocopy failed for $key (exit $LASTEXITCODE)" }
    Write-Host "Synced: $key -> $target"
}

Write-Host ""
Write-Host "Done. Run /reload-plugins in open sessions; new sessions load it on start."
