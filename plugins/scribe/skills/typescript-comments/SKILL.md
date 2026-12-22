---
name: typescript-comments
description: TSDoc and inline comment mechanics for TypeScript. Use when writing or reviewing TypeScript comments.
---

# TypeScript Comments Skill

TypeScript mechanics for the rules in `code-quality`'s Comments section and `prose`'s Line-breaks rule,
which apply here unchanged.

---

## File headers and package docs

Every file has one of the two.

- **File header** — `//` line comments at the very top, above the imports, followed by a blank line.
  It describes this file's role in one to three lines.
  Never a `/** */` block: the compiler attaches a leading doc block to the first declaration below it,
  so in a file without imports the header would turn into that declaration's doc.
- **Package doc** — a `/** */` block that opens the package's entry file and states what the package is for.
  It ends with the `@packageDocumentation` tag.
  The entry file is `index.ts`, or the file `package.json` names in `exports` or `main`;
  the package doc replaces the file header there.

```ts
// session-store.ts persists login sessions and expires them on logout or timeout.

import { createClient } from "redis";
```

```ts
/**
 * User authentication and session management for HTTP services.
 *
 * @packageDocumentation
 */

export { login, logout } from "./login.js";
```

---

## Symbol doc comments

Every function, method, class, interface, type alias and enum gets a TSDoc comment, exported or not.
So does every exported constant.
A member that inherits its doc already has one (see Interface implementations and overrides, below).

- A `/** */` block immediately before the declaration, with no blank line between comment and code.
  `//` comments never show in an editor's hover and never count as a doc.
- Open with a third-person verb phrase: "Retrieves the user…", not "getUser retrieves…" or "This function retrieves…".
- Never restate types: the signature carries them.
  No JSDoc `{type}` braces, no `@type`, `@param {string}` or `@returns {Promise<User>}`.
- **No `@param`, `@returns` or `@throws` tag lists.**
  When a parameter, the result or a thrown error needs a word, the summary's own sentences say it.
  A thrown error is not in the signature, so a meaningful one is named in the summary.
- Methods: don't repeat the class name ("Deletes this user," not "User deletes the user").
- Boolean-returning functions: "Reports whether," not "Returns true if."

**Bad — tells the steps, names a helper and a caller, and still does not say which text is valid:**

```ts
/**
 * First cuts the suffix with `String.slice`, then parses the rest and multiplies.
 * It is called by `checkConfig` before the size reaches the mount step.
 */
function parseSize(text: string): number {
```

**Good — tells what may go in, what comes out and when it fails:**

```ts
/**
 * Returns the bytes `text` names: a whole number above zero, optionally followed by KiB, MiB, GiB or TiB.
 * It throws `RangeError` for any other text.
 */
function parseSize(text: string): number {
```

**Bad — a tag list that restates the signature:**

```ts
/**
 * Gets a user.
 * @param id - The ID.
 * @returns The user.
 * @throws Error if not found.
 */
export async function getUser(id: number): Promise<User> {
```

**Good:**

```ts
/**
 * Retrieves the user with the given ID.
 * It rejects with `NotFoundError` when no user has the ID.
 */
export async function getUser(id: number): Promise<User> {
```

---

## Types, properties, constants and enums

- A property gets its own `/** */` comment above it only when its name and type don't convey its meaning;
  editors show it on hover.
- Document an invariant a value must hold that the type cannot express ("`end` is never before `start`").
- A related group gets one doc comment explaining the group's purpose:
  an enum, a union of literals, an `as const` object.
- A member of such a group gets a short `/** */` comment above it only when its name alone doesn't convey its meaning.

```ts
/** HTTP status codes the API returns. */
export const Status = {
  ok: 200,
  /** The request body failed schema validation. */
  badRequest: 400,
  notFound: 404,
} as const;
```

---

## Interface implementations and overrides

A class member that implements an interface member or overrides a base member gets no doc comment of its own:
the language service shows the interface's or base's doc on hover.
Write one only when the implementation adds behavior beyond that contract.
That doc comment may name the standard-library or language contract it satisfies, such as `Iterable`.

---

## Error handling

Wrap with `new Error("context", { cause: err })`.
It keeps the original error on the chain, where a caller or a log can read it.

```ts
throw new Error(`load user profile ${id}`, { cause: err });
```

---

## Suppression comments

A compiler or lint suppression states its reason.

- `// @ts-expect-error <reason>`, never `// @ts-ignore`:
  an expect-error fails the build once the error it suppresses goes away, so a stale suppression cannot linger.
- `// eslint-disable-next-line <rule> -- <reason>`, naming the rule;
  never a bare `eslint-disable` or one for a whole file.

---

## Block comments

No `/* block comments */` inside function bodies;
use `//` line comments only.
