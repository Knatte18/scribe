---
name: typescript-testing
description: TypeScript rules on top of testing, for vitest — table tests, promises, fake timers, mocks. Load before writing or reviewing TypeScript tests.
---

# TypeScript Testing Skill

Load `testing` first.

## Layout

- Use vitest, unless the project has another test framework. The rules here are for vitest.
- Run it with `vitest run`, also when the project's test script starts plain `vitest`:
  the plain form can keep running and never exit.
- Import `describe`, `it`, `expect` and `vi` from `"vitest"`, unless the project's config sets `globals: true`.
- Put tests in `<name>.test.ts` beside the module, unless the config says otherwise.
- Write one `describe` per unit, named after it.

## Table tests

Write cases that share setup and check with `it.each`:

```ts
describe("add", () => {
  it.each([
    { name: "two positives", a: 2, b: 3, want: 5 },
    { name: "two negatives", a: -1, b: -2, want: -3 },
  ])("sums $name", ({ a, b, want }) => {
    expect(add(a, b)).toBe(want);
  });
});
```

## Assertions

- Use `toBe` for a primitive, `toEqual` for a structure,
  and `toStrictEqual` when an `undefined` property or a class matters.
- Always `await` an assertion on a promise, such as `await expect(load()).rejects.toThrow(NotFoundError)`:
  without `await` it can fail unseen.
- When a callback must run, start the test with `expect.assertions(n)`.
- Write no snapshots: a snapshot expects whatever the code gave when it was made.

## Isolation

- Tests in one file share its module state: make mutable state in each test or in `beforeEach`.
- In a concurrent test, take `expect` from the test context: `it.concurrent("...", async ({ expect }) => ...)`.
- Change environment variables and globals with `vi.stubEnv` and `vi.stubGlobal`.
  Undo them in `afterEach` with `vi.unstubAllEnvs` and `vi.unstubAllGlobals`.
- Make a temporary directory with `fs.mkdtemp` under `os.tmpdir()`, and remove it in `afterEach`.

## Time

- Test code that waits, and has no clock to pass in, with `vi.useFakeTimers()`.
  Move the clock with `await vi.advanceTimersByTimeAsync(ms)`, and call `vi.useRealTimers()` in `afterEach`.
- When there is no signal to wait for, poll with `vi.waitFor`.

## Fakes

- Pass a fake in as a parameter.
  Use `vi.mock` only for an outside package that cannot be passed in.
- Undo `vi.spyOn` in `afterEach` with `vi.restoreAllMocks()`.

## Types

- When a library's exported types are part of what it promises, test them with `expectTypeOf` in `*.test-d.ts`,
  and run them with `vitest run --typecheck`.
