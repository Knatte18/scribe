---
name: typescript-testing
description: Testing conventions for TypeScript projects with vitest. Use when writing tests.
---

# TypeScript Testing Skill

TypeScript-specific testing mechanics with vitest, on top of `testing`, which this skill does not restate.

---

## Framework and naming

- vitest.
  Import `describe`, `it`, `expect` and `vi` from `"vitest"` in every test file;
  a project whose vitest config sets `globals: true` needs no import.
- `<name>.test.ts` beside the module it tests, unless the project's vitest config sets another `include` pattern.
- One `describe` per unit under test, named after it;
  each `it` reads as a sentence with it: `describe("parseDuration")` and `it("rejects a negative amount")`.
- Test a module through its exports.
  Never export a symbol only so a test can reach it:
  a behavior the exports cannot reach is either dead or belongs to a module of its own.

## Table-driven tests

The pattern for every multi-scenario test is `it.each` over an array of objects, one row per case.

```ts
import { describe, expect, it } from "vitest";
import { add } from "./add.js";

describe("add", () => {
  it.each([
    { name: "two positives", a: 2, b: 3, want: 5 },
    { name: "two negatives", a: -1, b: -2, want: -3 },
  ])("sums $name", ({ a, b, want }) => {
    expect(add(a, b)).toBe(want);
  });
});
```

- Each row carries a `name` the title interpolates with `$name`, so a failure names its row.

## Assertions

- `toBe` for primitives and identity;
  `toEqual` for a structure;
  `toStrictEqual` when an `undefined` property or a class instance's type is part of the contract.
- No `toBeTruthy`, `toBeDefined` or `toContain` where the exact value is known.
- A thrown error: `expect(() => parse("")).toThrow(ParseError)`, or `.toThrow("exact message")`.
- A promise: `await expect(load()).resolves.toEqual(want)` or `await expect(load()).rejects.toThrow(NotFoundError)`.
  Always `await` it:
  an un-awaited `resolves` or `rejects` assertion finishes after the test and never fails it.
- A callback that must run: `expect.assertions(n)` at the start of the test, so a callback that never fires fails it.
- No `toMatchSnapshot` or `toMatchInlineSnapshot`:
  a snapshot's expected value is whatever the code produced when it was written, so it checks nothing.
  Write the expected value as a literal.

## Isolation and parallelism

- vitest runs test files in parallel workers and the tests within a file one after another.
  A file's tests share its module state:
  keep mutable state inside each test or rebuild it in `beforeEach`, never in a module-level `let`.
- `describe.concurrent` and `it.concurrent` run a file's tests concurrently;
  their tests take `expect` from the test context, so a failure is reported against the right test:
  `it.concurrent("…", async ({ expect }) => …)`.
- A test that changes process-global state, such as `process.env`, never runs concurrently;
  it restores that state in `afterEach`.
  Prefer `vi.stubEnv` and `vi.stubGlobal`, restored by `vi.unstubAllEnvs` and `vi.unstubAllGlobals`.
- Temporary files go in a directory the test or `beforeEach` makes with `fs.mkdtemp`, under `os.tmpdir()`.
  `afterEach` removes it with `fs.rm(dir, { recursive: true, force: true })`.

## Time

- Inject a clock or a duration as a parameter or option, never a module-level variable a test overwrites.
- Time-driven code with no injectable clock runs under `vi.useFakeTimers()`:
  advance it with `await vi.advanceTimersByTimeAsync(ms)` and set the date with `vi.setSystemTime`.
  Call `vi.useRealTimers()` in `afterEach`.
- Never wait out real time with `await new Promise((resolve) => setTimeout(resolve, ms))`.
  Wait on the promise or event the code under test exposes;
  poll with `vi.waitFor` only when none exists.

## Mocks, stubs and fakes

- Pass a fake or a stub in through a parameter or constructor.
  `vi.fn()` serves as a stub that returns fixed data;
  assert on its calls only where it stands in for an external dependency.
- `vi.mock` replaces a module for the whole file.
  Use it only for an external package with no injection point, never for the project's own modules.
- `vi.spyOn` patches a live object;
  restore it with `vi.restoreAllMocks()` in `afterEach`, or set `restoreMocks: true` in the vitest config.

## Type-level tests

When a library's exported types are part of its contract, pin them with `expectTypeOf` in `*.test-d.ts` files;
`vitest run --typecheck` runs them.
Code whose types only serve its own implementation gets no type-level tests: the type check of the build covers it.

## Project conventions

A project's `CLAUDE.md` states its own strategy and overrides these defaults:
vitest projects or workspaces, include patterns, tiers that keep slow tests out of the default run.
