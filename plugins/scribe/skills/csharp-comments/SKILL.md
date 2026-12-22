---
name: csharp-comments
description: XML doc and inline comment rules for C#/.NET. Use when writing C# comments.
---

# Comments and Documentation Skill

**Load `scribe:code-quality` first — its Comments section is the language-agnostic base.**

Guidelines for code comments and XML documentation in C#/.NET.

---

## File header

Every file has a header; see `scribe:code-quality`'s Comments section for what it holds.
In C#, the header is a `///` comment block placed above the `using` statements and the `namespace` declaration.

**Example:**

```csharp
/// OrderProcessor.cs validates, prices, and persists orders.

using System;

namespace Checkout
{
```

## XML documentation

- Every method and type **must** have a `/// <summary>` XML doc comment, `public` or not.
  A member that implements an interface member or overrides a base member has `/// <inheritdoc/>` instead (see below).
- The summary says WHAT: what goes in, what comes out, what changes and when it fails.
  It never says HOW, and never names a caller.
- **Never write `<param>`, `<typeparam>`, `<returns>` or `<exception>` tags** as a list down a member's XML doc.
  The `/// <summary>` alone is the doc;
  when a parameter, the return value or a thrown exception needs a word, the summary's own sentences say it.

**Bad example** — tells the steps, names a helper and a caller, and still does not say which text is valid:

```csharp
/// <summary>
/// First cuts the suffix with <see cref="string.Substring(int, int)"/>, then parses the rest and multiplies.
/// It is called by CheckConfig before the size reaches the mount step.
/// </summary>
private static ulong ParseSize(string text) {
```

**Good example** — tells what may go in, what comes out and when it fails:

```csharp
/// <summary>
/// Returns the bytes the text names: a whole number above zero, optionally followed by KiB, MiB, GiB or TiB.
/// It throws <see cref="FormatException"/> for any other text.
/// </summary>
private static ulong ParseSize(string text) {
```

**Bad example** — a tag list:

```csharp
/// <summary>
/// Reserves stock for an order line.
/// </summary>
/// <param name="sku">The SKU.</param>
/// <param name="quantity">The quantity.</param>
/// <returns>The reservation.</returns>
/// <exception cref="InvalidOperationException">Thrown when stock is short.</exception>
public Reservation ReserveStock(string sku, int quantity) {
```

**Good example:**

```csharp
/// <summary>
/// Reserves the given quantity of a SKU against warehouse stock and returns the unconfirmed reservation.
/// It throws <see cref="InvalidOperationException"/> when the warehouse holds less than the quantity.
/// </summary>
public Reservation ReserveStock(string sku, int quantity) {
```

## Interface implementations and overrides — use `<inheritdoc/>`, never duplicate

- When a member implements an interface member or overrides a base member,
  **never repeat** the inherited `/// <summary>` on it.
- **Always write `/// <inheritdoc/>`** on the implementation or override.
  This makes the inheritance explicit and signals to future readers (and to Claude)
  that the doc lives on the interface or base member, and no new docstring is needed here.
- Only write a fresh `/// <summary>` on such a member when it adds information beyond the inherited contract.

## Line-wrap style

XML-doc tooling collapses consecutive `///` comment lines into one rendered paragraph, the same way CommonMark does for markdown, so a semantic line break is invisible to a reader of the rendered doc.
See `prose`'s Line-breaks rule for the full rule.

**Bad example:**

```csharp
/// <summary>
/// Stores the order at catalog prices, less any active discount codes, and returns
/// its confirmation number. An order with an unknown product is not stored, and the
/// method throws <see cref="ArgumentException"/>.
/// </summary>
public string ProcessOrder(Order order) {
```

**Good example:**

```csharp
/// <summary>
/// Stores the order at catalog prices, less any active discount codes, and returns its confirmation number.
/// An order with an unknown product is not stored,
/// and the method throws <see cref="ArgumentException"/>.
/// </summary>
public string ProcessOrder(Order order) {
```
