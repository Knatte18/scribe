---
name: typescript-build
description: Type-check, lint, build and test commands for TypeScript. Use after completing a task.
---

# TypeScript Build Skill

Type-check, lint, build and test configuration for TypeScript projects.
A project's own `CLAUDE.md` overrides any default here:
package scripts, test tiers, or a tool the project hasn't adopted.

---

## Package manager

Run every tool through the project's package manager, which its lockfile names:

| Lockfile | Run a script | Run a tool from `node_modules` |
| --- | --- | --- |
| `package-lock.json` | `npm run <script>` | `npx <tool>` |
| `pnpm-lock.yaml` | `pnpm run <script>` | `pnpm exec <tool>` |
| `yarn.lock` | `yarn run <script>` | `yarn <tool>` |
| `bun.lock` or `bun.lockb` | `bun run <script>` | `bunx <tool>` |

The commands below use `npx`;
substitute the project's runner.

## Build commands

Run these after completing a task, to verify correctness:

```bash
npx prettier --write <changed-files>
npx tsc --noEmit
npx eslint .
npm run build
npx vitest run
```

- **Prefer the project's own script** for a step when `package.json` defines one, such as `typecheck`, `lint` or `build`:
  it carries the project's flags.
- **Type-check:** when `tsconfig.json` has `references`, run `npx tsc -b` instead of `npx tsc --noEmit`.
- **Lint and format:** run `eslint` only when the project has an ESLint config.
  Run `prettier` only when it has a Prettier config or a `prettier` key in `package.json`.
  A project with neither skips those steps.
- **Build:** run it only when `package.json` defines a `build` script.
- **Tests:** always `vitest run`, never bare `vitest`: in a terminal bare `vitest` starts watch mode and never exits.
  When `package.json`'s `test` script is a bare `vitest`, run `npm test -- --run`.

**Convention:** the writing formatters, `prettier --write` and `eslint --fix`, run on changed files only.
Type-check, build, test, and the read-only lint stay whole-project.

**Never pipe the gating invocation** to `grep`, `tail` or `head`:
the pipeline returns the last command's exit status, so a failing type-check or suite would pass the check.

## Failure handling

- **Type-check or build fails** — analyze the error, fix the issue, retry.
  Never silence an error with `any`, a non-null `!` or a `@ts-expect-error` the code does not need.
- **Lint fails** — fix the violation and retry.
  Disable a rule for a line only when it does not apply there, naming the rule and the reason.
- **Tests fail** — analyze the failure, fix the code or the test, retry.
- **A fix needs changes beyond the current task's scope** — stop and report it.
- Never skip or disable a failing test: no `it.skip`, `it.only` or `it.todo` left in place of it.

---

## Tool installation

Every tool is a dev dependency of the project, run from its `node_modules`;
never install one globally.

- **`node_modules` missing** — install from the lockfile with the runner's frozen install:
  `npm ci`, `pnpm install --frozen-lockfile`, `yarn install --immutable` (`--frozen-lockfile` on Yarn 1)
  or `bun install --frozen-lockfile`.
  If the install fails, report the failure and stop.
- **TypeScript or vitest not among the dev dependencies** — report it, then stop.
- **ESLint or Prettier not among the dev dependencies** — the project has not adopted it;
  skip its step and say so in the summary.
- Never add a dependency or change the lockfile to make a step run.

Never skip a step silently.

---

## Project configuration

### Test discovery

Before running tests, confirm the project is testable:

1. Look for a `vitest.config.*`, or a `test` key in `vite.config.*`.
   Its `include` pattern names the test files;
   without one, vitest finds files matching `**/*.{test,spec}.?(c|m)[jt]s?(x)`, such as `*.test.ts` and `*.spec.tsx`.
2. If no test file matches, report "No test files found" rather than running vitest:
   it exits non-zero when it finds none.

### Defaults

- Type-check the project the root `tsconfig.json` describes.
- Run every test vitest finds from the project root.

### Per-project overrides

A project states these in its own `CLAUDE.md` when the defaults don't apply:

- A workspace package or vitest project to build or test, rather than the root.
- A tsconfig other than the root one, such as `tsconfig.build.json`.
- vitest flags (`--coverage`, `--project`, a reporter).
- Test tiers that keep slower tests out of the default run.
