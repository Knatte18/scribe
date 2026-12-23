---
name: golang-code
description: Go rules on top of code-quality — file and package docs, doc comments, error wrapping. Load before writing or reviewing Go code.
---

# Go Code Skill

Load `code-quality` first.

## File and package docs

Every file has one of the two:

- A file header, with a blank line between it and `package`.
  It says in one to three lines what this file does in the package.
- A package doc, in one file per package, with no blank line before `package`.
  It starts with `Package <name>`. Put it in `doc.go` when the package is large, otherwise in the main file.

```go
// handlers_auth.go implements the HTTP handlers for login, logout and token refresh.
// Every response body is JSON, errors included.

package auth
```

## Doc comments

- Put the comment right above the declaration, and start it with the symbol's name.
- Leave the type's name out of a method's comment: the receiver shows it.
- For a type, say what its zero value means, and whether it is safe for concurrent use, when a reader needs to know.
- When a method satisfies a standard-library interface, `// Write implements io.Writer.` is enough.
- Give a group of constants or variables one comment, and an item its own only when its name does not explain it.

```go
// parseSize returns the bytes text names: a whole number above zero, optionally followed by KiB, MiB, GiB or TiB.
func parseSize(text string) (uint64, error) {
```

```go
// HTTP status codes the API returns.
const (
	StatusOK = 200
	// StatusBadRequest means the request body failed schema validation.
	StatusBadRequest = 400
	StatusNotFound   = 404
)
```

- Inside a function, use `//` comments only.

## Errors

- When you wrap an error, use `%w`: `fmt.Errorf("load user profile: %w", err)`.
