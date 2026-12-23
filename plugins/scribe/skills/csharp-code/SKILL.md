---
name: csharp-code
description: C#/.NET rules on top of code-quality — file headers, XML docs, error wrapping, dotnet flags. Load before writing or reviewing C# code.
---

# C# Code Skill

Load `code-quality` first.

## File headers

Put the header in `///` lines above the `using` statements.

```csharp
/// OrderProcessor.cs validates, prices and stores orders.

using System;
```

## XML docs

- Write the docstring in `/// <summary>` alone.
  Write no `<param>`, `<typeparam>`, `<returns>` or `<exception>` tags.
- On a member that implements an interface member or overrides a base member, write `/// <inheritdoc/>`.
  Write a summary there only when the member adds behavior.

```csharp
/// <summary>
/// Reserves the given quantity of a product in the warehouse and returns the unconfirmed reservation.
/// The warehouse must hold at least the quantity.
/// </summary>
public Reservation ReserveStock(string productCode, int quantity) {
```

## Errors

- When you wrap an exception, pass the original as `innerException`.

## Building and testing

- Run `dotnet build` and `dotnet test` with `-p:UseSharedCompilation=false /nr:false`:
  without them, leftover build processes can lock files and stall a later run.
