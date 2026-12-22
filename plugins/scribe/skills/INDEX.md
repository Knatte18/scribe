# Scribe Skills

| Skill | Description |
| --- | --- |
| [prose](prose/SKILL.md) | Precision and terseness rules for every piece of text an agent writes — chat replies, markdown files, code comments, docstrings. Always active. |
| [conversation](conversation/SKILL.md) | Interaction rules for chat replies — tone, reply length, user choices, file/shell conventions. Always active. Builds on `prose`. |
| [code-quality](code-quality/SKILL.md) | Strict, clean code guidelines, including comments and docstrings — naming, function length, abstraction, error handling, file organization, and comment content. Use before editing code. |
| [testing](testing/SKILL.md) | Language-agnostic testing principles. Use when writing or reviewing tests. |
| [golang-comments](golang-comments/SKILL.md) | Godoc and inline comment mechanics for Go. Use when writing or reviewing Go comments. |
| [golang-build](golang-build/SKILL.md) | Build and test commands for Go. Use after completing a task. |
| [golang-testing](golang-testing/SKILL.md) | Testing conventions for Go projects. Use when writing tests. |
| [python-comments](python-comments/SKILL.md) | Docstring and inline comment rules for Python. Use when writing Python comments. |
| [python-build](python-build/SKILL.md) | Build and test commands for Python projects. Use after completing a task. |
| [python-testing](python-testing/SKILL.md) | Testing conventions for Python projects. Use when writing tests. |
| [csharp-comments](csharp-comments/SKILL.md) | XML doc and inline comment rules for C#/.NET. Use when writing C# comments. |
| [csharp-build](csharp-build/SKILL.md) | Build and test commands for C#/.NET. Use after completing a task. |
| [csharp-testing](csharp-testing/SKILL.md) | Testing conventions for C#/.NET projects. Use when writing tests. |
| [typescript-comments](typescript-comments/SKILL.md) | TSDoc and inline comment mechanics for TypeScript. Use when writing or reviewing TypeScript comments. |
| [typescript-build](typescript-build/SKILL.md) | Type-check, lint, build and test commands for TypeScript. Use after completing a task. |
| [typescript-testing](typescript-testing/SKILL.md) | Testing conventions for TypeScript projects with vitest. Use when writing tests. |
| [handoff](handoff/SKILL.md) | Write a handoff document so a fresh session can continue this conversation's work. |

`prose` and `conversation` are always active by default: `hooks/hooks.json` ships a `SessionStart` hook that asks the agent to load `scribe:conversation`, which builds on `scribe:prose`, once at the start of every session.
The hook prints nothing when the `SCRIBE_NO_SESSION_REMINDER` environment variable is non-empty;
set it if you load the skills another way.
The hook can only ask, not force-load;
a tool that writes its own agent prompts should also name the skills it wants loaded.
