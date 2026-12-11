---
name: typescript-comments
description: TSDoc and inline comment mechanics for TypeScript. Use when writing or reviewing TypeScript comments.
---

# TypeScript Comments Skill

TypeScript-specific mechanics for comments and documentation.
See `code-quality`'s Comments section for the underlying rule and for whether to write one at all (restraint first):
a comment is a standalone contract, never in terms of another named symbol.
This skill assumes that call is already made;
every example below follows the rule.

---

## File headers and package docs

See `code-quality`'s Comments section for the file-header rule and its sole-file exception.

- **File header** — `//` line comments at the very top, above the imports, followed by a blank line.
  It describes this file's role in one to three lines.
  Never a `/** */` block: the compiler attaches a leading doc block to the first declaration below it,
  so in a file without imports the header would turn into that declaration's doc.
- **Package doc** — a `/** */` block that opens the package's entry file and states what the package is for.
  It ends with the `@packageDocumentation` tag.
  The entry file is `index.ts`, or the file `package.json` names in `exports` or `main`;
  the package doc replaces the file header there.

**Example — file header:**

```ts
// session-store.ts persists login sessions in Redis and expires them on logout or timeout.
// Each exported function owns one session operation.

import { createClient } from "redis";
```

**Example — package doc:**

```ts
/**
 * User authentication and session management for HTTP services.
 * It handles login, token validation and logout.
 *
 * @packageDocumentation
 */

export { login, logout } from "./login.js";
```

---

## Exported symbol doc comments

Every exported function, class, interface, type alias, enum and constant gets a TSDoc comment.

- A `/** */` block immediately before the declaration, with no blank line between comment and code.
  `//` comments never show in an editor's hover and never count as a doc.
- Open with a third-person verb phrase: "Retrieves the user…", not "getUser retrieves…" or "This function retrieves…".
- State what the symbol does **and** why it exists — not a restatement of the name.
- Never restate types: the signature carries them.
  No JSDoc `{type}` braces, no `@type`, `@param {string}` or `@returns {Promise<User>}`.
- **No `@param`, `@returns` or `@throws` tag lists.**
  The summary is the doc;
  when a parameter, the result or a thrown error needs a word, the summary's own sentences say it.
  A thrown error is not in the signature, so a meaningful one is named in the summary.
- Methods: don't repeat the class name ("Deletes this user," not "User deletes the user").
- Boolean-returning functions: "Reports whether," not "Returns true if."

**Bad — leans on another symbol to be readable (the rule this skill exists to catch):**

```ts
/** Like listUsers but for a single ID, and skips the cache loadSession uses. */
export async function getUser(id: number): Promise<User> {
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

**Good — standalone, states what and why, nothing else:**

```ts
/**
 * Retrieves a user by ID from the database.
 * Login uses it to load the user's profile and verify credentials.
 * It rejects with `NotFoundError` when no user has the ID.
 */
export async function getUser(id: number): Promise<User> {
```

---

## Types and interfaces

Document what a value of the type represents, not just its name.

- State the purpose and domain meaning of the type.
- A property gets its own `/** */` comment above it only when its name and type don't convey its meaning;
  editors show it on hover.
- Document an invariant a value must hold that the type cannot express ("`end` is never before `start`").

**Example:**

```ts
/**
 * An authenticated user as the session layer sees it.
 * A value is only valid after login has verified its credentials.
 */
export interface User {
  id: number;
  email: string;
  /** Unix time in milliseconds after which the session must log in again. */
  expiresAt: number;
}
```

---

## Constants and enums

- A related group gets one doc comment explaining the group's purpose:
  an enum, a union of literals, an `as const` object.
- A member gets a short `/** */` comment above it only when its name alone doesn't convey its meaning.
  It never takes an end-of-line comment (see `code-quality`'s Comments section).

**Example:**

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
A comment may name the standard-library or language contract it satisfies, such as `Iterable`:
that is the language-contract exception from `code-quality`'s Comments section.

**Example:**

```ts
/** Implements `Iterable` by yielding the queued jobs in priority order without draining the queue. */
[Symbol.iterator](): Iterator<Job> {
```

---

## Line-wrap style

Editors and TSDoc tooling render a doc comment as markdown, collapsing consecutive lines into one paragraph,
so a semantic line break is invisible to a reader of the rendered doc.
See `prose`'s Line-breaks rule for the full rule.

**Bad — fixed-column wrap, breaking mid-phrase:**

```ts
/**
 * Reads every position file in dir and validates each one against the
 * schema. It merges the valid files into a single portfolio, and it rejects
 * if any file fails validation or two files declare the same position ID.
 */
export async function loadPortfolio(dir: string): Promise<Portfolio> {
```

**Good — one sentence per line, breaking at the independent clause:**

```ts
/**
 * Reads every position file in dir and validates each one against the schema.
 * It merges the valid files into a single portfolio,
 * and it rejects if any file fails validation or two files declare the same position ID.
 */
export async function loadPortfolio(dir: string): Promise<Portfolio> {
```

---

## Inline comments — restraint first

See `code-quality`'s Restraint-first rule — applied to TypeScript below.

**Good — silent where the code is self-evident, one comment where the ordering constraint isn't:**

```ts
export function processOrder(order: Order): void {
  // Check availability for every item before reserving any of them:
  // a partial reservation followed by a failure would leak stock with no rollback path.
  for (const item of order.items) {
    if (!warehouse.hasStock(item.id)) {
      throw new OutOfStockError(item.id);
    }
  }

  for (const item of order.items) {
    warehouse.decrementStock(item.id, item.quantity);
  }
}
```

---

## Error handling

- Wrap with `new Error("context", { cause: err })`.
  It keeps the original error on the chain, where a caller or a log can read it.
  Naming `Error` and its `cause` option here is the stdlib-contract exception, not a violation.
- Comment why you're wrapping, per `code-quality`'s restraint rule — only when it's not self-evident.

**Example:**

```ts
try {
  return await db.query(sql);
} catch (err) {
  // Wrapped so the request log shows which profile load failed,
  // while the driver's error stays readable on `cause`.
  throw new Error(`load user profile ${id}`, { cause: err });
}
```

---

## Suppression comments

A compiler or lint suppression states its reason.

- `// @ts-expect-error <reason>`, never `// @ts-ignore`:
  an expect-error fails the build once the error it suppresses goes away, so a stale suppression cannot linger.
- `// eslint-disable-next-line <rule> -- <reason>`, naming the rule;
  never a bare `eslint-disable` or one for a whole file.

---

## Prohibited patterns

See `code-quality`'s Prohibited list;
every pattern on it applies here unchanged.
One TypeScript-specific addition:

- **No `/* block comments */` inside function bodies.**
  Use `//` line comments only.
