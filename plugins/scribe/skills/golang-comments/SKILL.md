---
name: golang-comments
description: Godoc and inline comment mechanics for Go. Use when writing or reviewing Go comments.
---

# Go Comments Skill

Go-specific mechanics for comments and documentation.
See `code-quality`'s Comments section for what a doc comment holds — WHAT, never HOW.
It also says when to comment inside a function.

---

## File-level and package doc comments

Every file has one of the two.
Go distinguishes them by whether a blank line separates the comment from `package`:

- **File-level comment** (every file without the package doc, blank line before `package`) — describes this file's role within the package, not the package itself, in one to three lines.
- **Package doc comment** (exactly one file per package, no blank line before `package`) — starts with `Package <name>`, states what the package is for.
  Use `doc.go` when the package is large;
  otherwise the main file.

**Example — file-level:**

```go
// handlers_auth.go implements the HTTP handlers for login, logout, and token refresh.
// Every response body is JSON, errors included.

package auth
```

**Example — package doc, no blank line:**

```go
// Package auth provides user authentication and session management.
// It handles login, token validation, and logout for HTTP services.
package auth
```

---

## Symbol doc comments

Every function, method and type gets a doc comment, exported or not.
So does every exported constant and variable, alone or through its group's comment (see Constants and variables, below).

- Immediately before the declaration, no blank line between comment and code.
- Begin with the name of the symbol — Go's required self-reference, not a cross-reference violation.
- State what goes in, what comes out, what changes and when it fails — not a restatement of the name.
- Methods: don't repeat the type name — the receiver is already part of the signature ("Delete removes this user," not "User deletes the user").
- Boolean-returning functions: "reports whether," not "returns true if" ("IsActive reports whether the account is active," not "...returns true if...").

**Bad — tells the steps, names a helper and a caller, and still does not say which text is valid:**

```go
// parseSize first cuts the suffix with strings.CutSuffix, then parses the rest and multiplies.
// It is called by checkConfig before the size reaches the mount step.
func parseSize(text string) (uint64, error) {
```

**Good — tells what may go in, what comes out and when it fails:**

```go
// parseSize answers the bytes text names: a whole number above zero, optionally followed by KiB, MiB, GiB or TiB.
// It refuses any other text.
func parseSize(text string) (uint64, error) {
```

---

## Types

Document what an instance of the type represents, not just its name.

- State the purpose and domain meaning of the type.
- Document the zero value if it's meaningful or behaves differently than a reader might expect.
- Document concurrency safety if the type is used concurrently ("safe for concurrent use" / "not safe for concurrent use without external synchronization").

**Example:**

```go
// User represents an authenticated user in the system.
// The zero User value is not valid and must not be used.
// User is safe for concurrent reads but not concurrent writes.
type User struct {
	ID    int
	Email string
}
```

---

## Constants and variables

- A group of related constants/variables gets one introductory comment explaining the group's purpose.
- An individual item gets a short comment on the line above it only when the name alone doesn't convey the meaning — never an end-of-line comment (see `code-quality`'s Comments section).

**Example:**

```go
// HTTP status codes used by the API.
const (
	// StatusOK indicates the request succeeded.
	StatusOK = 200
	// StatusBadReq indicates the request was malformed.
	StatusBadReq = 400
	// StatusNotFound indicates the resource does not exist.
	StatusNotFound = 404
)
```

---

## Interface implementations

A doc comment may name the standard-library or language interface its method satisfies, such as `io.Writer` or `error`.
That one line is enough;
write more only when the implementation adds behavior beyond the interface contract.
A method that satisfies any other interface says what it does, as every function does, without naming the interface.

**Example:**

```go
// Write implements io.Writer.
func (b *Buffer) Write(p []byte) (int, error) {
	return b.buf.Write(p)
}
```

---

## Line-wrap style

Godoc collapses consecutive `//` comment lines into one rendered paragraph, the same way CommonMark does for markdown, so a semantic line break is invisible to a reader of the rendered doc.
See `prose`'s Line-breaks rule for the full rule.

**Bad — fixed-column wrap, breaking mid-phrase:**

```go
// LoadPortfolio returns one Portfolio holding the positions of every position file in
// dir. A dir without position files gives an empty Portfolio, and an invalid file or a
// position ID that two files declare gives an error.
func LoadPortfolio(dir string) (*Portfolio, error) {
```

**Good — one sentence per line, breaking at the independent clause:**

```go
// LoadPortfolio returns one Portfolio holding the positions of every position file in dir.
// A dir without position files gives an empty Portfolio,
// and an invalid file or a position ID that two files declare gives an error.
func LoadPortfolio(dir string) (*Portfolio, error) {
```

---

## Comments inside a function

See `code-quality`'s "Comments inside a function" — applied to Go below.

**Good — silent where the code is self-evident, one comment where the ordering constraint isn't:**

```go
func ProcessOrder(order *Order) error {
	// Check availability for every item before reserving any of them:
	// a partial reservation followed by a failure would leak stock with no rollback path.
	for _, item := range order.Items {
		if !warehouse.HasStock(item.ID) {
			return fmt.Errorf("item out of stock: %d", item.ID)
		}
	}

	for _, item := range order.Items {
		warehouse.DecrementStock(item.ID, item.Qty)
	}
	return nil
}
```

---

## Error handling

- Wrap with `fmt.Errorf("context: %w", err)` to preserve the error chain so callers can use `errors.Is`/`errors.Unwrap`.
- Comment why you're wrapping only when it's not self-evident.

**Example:**

```go
if err := db.Query(ctx, sql); err != nil {
	// Wrapped so callers upstream can errors.Is() this against ErrUserNotFound
	// without needing to know this call goes through the database layer at all.
	return fmt.Errorf("load user profile: %w", err)
}
```

---

## Prohibited patterns

What `code-quality`'s Comments section prohibits applies here unchanged.
One Go-specific addition:

- **No `/* block comments */` inside function bodies.**
  Use `//` line comments only.
