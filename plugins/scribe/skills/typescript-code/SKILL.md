---
name: typescript-code
description: TypeScript rules on top of code-quality — file headers, TSDoc, error wrapping, suppressions, package manager. Load before writing or reviewing TypeScript code.
---

# TypeScript Code Skill

Load `code-quality` first.

## File headers and package docs

Every file has one of the two:

- A file header, in `//` lines above the imports, with a blank line after it.
  Never use a `/** */` block there: the compiler takes it as the doc of the first declaration.
- A package doc, in the package's entry file: a `/** */` block that ends with `@packageDocumentation`.

```ts
// session-store.ts stores login sessions and expires them on logout or timeout.

import { createClient } from "redis";
```

## Doc comments

- Write the docstring in a `/** */` block right above the declaration: an editor shows no other kind.
- Write no `@param`, `@returns` or `@throws` tags, and no types: the signature has them.
- Give a property or a member of a group its own comment only when its name and type do not explain it,
  such as "`end` is never before `start`".
- On a member that implements an interface member or overrides a base member, write nothing:
  the editor shows the inherited doc.

```ts
/**
 * Returns the bytes `text` names: a whole number above zero, optionally followed by KiB, MiB, GiB or TiB.
 */
function parseSize(text: string): number {
```

```ts
/** HTTP status codes the API returns. */
export const Status = {
  ok: 200,
  /** The request body failed schema validation. */
  badRequest: 400,
  notFound: 404,
} as const;
```

- Inside a function, use `//` comments only.

## Errors

- When you wrap an error, use `cause`: ``new Error(`load user profile ${id}`, { cause: err })``.

## Suppressions

- Use `// @ts-expect-error <reason>`, never `// @ts-ignore`: it fails the build once the error is gone.
- Use `// eslint-disable-next-line <rule> -- <reason>`.
- Never silence a type error with `any` or `!`.

## Commands

- Run tools with the package manager the lockfile names: npm, pnpm, yarn or bun.
  Use the project's own script when `package.json` has one.
- Never add a dependency or change the lockfile to make a check run.
