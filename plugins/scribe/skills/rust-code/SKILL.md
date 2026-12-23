---
name: rust-code
description: Rust rules on top of code-quality — module and item docs, error wrapping, unsafe, suppressions, cargo commands. Load before writing or reviewing Rust code.
---

# Rust Code Skill

Load `code-quality` first.

## File and crate docs

- Put the file header in `//!` lines at the top of the file, above the `use` lines.
- In `lib.rs` or `main.rs` the header is the crate's package doc.

```rust
//! Stores login sessions and expires them on logout or timeout.

use std::collections::HashMap;
```

## Doc comments

- Write the docstring in `///` lines right above the item, and above its attributes, such as `#[derive(Debug)]`.
- Write sentences, with no `# Arguments`, `# Returns`, `# Errors` or `# Panics` section.
- Give an `unsafe fn` a `# Safety` section that says what the caller must make sure of.
- Give a field or an enum variant its own comment only when its name and type do not explain it.
- On a method that implements a trait, write nothing: the documentation shows the trait's.

```rust
/// Returns the bytes `text` names: a whole number above zero, optionally followed by KiB, MiB, GiB or TiB.
fn parse_size(text: &str) -> Result<u64, SizeError> {
```

- Inside a function, use `//` comments only.

## Errors

- Pass an error on with `?`.
- When you wrap an error, keep the original as its `source()`, with the error crate the project already uses:
  `#[source]` or `#[from]` in `thiserror`, `.context("load user profile")` in `anyhow`.
- Never call `unwrap` or `expect` on outside data.
  For a state that cannot happen, use `expect` with the reason it cannot, or `unreachable!`.

## Unsafe code

- Write `unsafe` only when safe Rust cannot do the job.
- Put a `// SAFETY:` comment above every `unsafe` block that says why its conditions hold.

## Suppressions

- Use `#[expect(<lint>, reason = "...")]` (Rust 1.81 and later) on the smallest item, never `#[allow]`:
  it warns once the problem is gone.

## Commands

- Lint with `cargo clippy --all-targets`: without the flag, the tests are not checked.
- Test with `cargo test`, without `--all-targets`: that flag leaves out the examples in the docs.
- Add `--locked` when `Cargo.lock` is committed, unless the task changes the dependencies.
  Never add a dependency or change the lockfile to make a check run.
