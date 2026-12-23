# scribe

Shared writing and code conventions for Claude Code sessions.
The `scribe` plugin holds the rules for how an agent writes:
prose, chat replies, code and its comments, tests, handoff documents,
and code and tests in Go, Python, C#, TypeScript and Rust.
Every project and tool that relies on them reads one copy instead of keeping its own.
[plugins/scribe/skills/INDEX.md](plugins/scribe/skills/INDEX.md) lists the skills.
`examples/` shows code written with the skills.

## Install

```
/plugin marketplace add Knatte18/scribe
/plugin install scribe@scribe
```

Install it once per machine at user level;
its skills are then available in every session.

The plugin's `SessionStart` hook ([plugins/scribe/hooks/hooks.json](plugins/scribe/hooks/hooks.json)) asks the agent to load `scribe:conversation` and `scribe:prose`.
It prints nothing when the `SCRIBE_NO_SESSION_REMINDER` environment variable is non-empty;
set it, for example to `1`, if you load the skills another way.

The marketplace also carries `prowler` (`/plugin install prowler@scribe`).
It fetches pages that `WebFetch` cannot read, such as bot-blocked or JS-rendered ones, as markdown, and searches and reads GitHub repositories without cloning them.
The fetcher needs a Go toolchain, which builds it on first run, and the GitHub skill needs an authenticated `gh`;
see [plugins/prowler/README.md](plugins/prowler/README.md).

## Deploying an edit

Run `./update-plugins.sh` (`update-plugins.ps1` on Windows) after changing a plugin.
It mirrors each installed plugin's source into the cache directory that `~/.claude/plugins/installed_plugins.json` records for it, and skips a plugin that is not installed.
The shell script needs `jq` and `rsync`.
The version stays fixed at `1.1.0` and is never bumped: the cache path contains the version, so a bump moves the plugin to a new directory, and `update-plugins` deploys without one.

## Examples

[examples/](examples/) shows how code looks when it follows the skills: the same small stock library, with its tests, once per language.
Rewrite the examples whenever the skills change, so that the diff shows the effect.
No plugin ships them.

## Repo-specific conventions

The `scribe` skills hold no repository's or tool's conventions.
A project's own conventions — test tiers, build tags, tools it has or hasn't adopted, where its task state lives — belong in that project's `CLAUDE.md`, or in a thin plugin of its own layered on top of scribe, and they override scribe's defaults.
