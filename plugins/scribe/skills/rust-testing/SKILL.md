---
name: rust-testing
description: Rust rules on top of testing — where tests stand, table tests, shared process state, temporary files, paused time. Load before writing or reviewing Rust tests.
---

# Rust Testing Skill

Load `testing` first.

## Layout

- Use the built-in `#[test]`, and a test crate such as `rstest` only when the project already has it.
- Put tests in `tests/`, one file per area: they see only the crate's public items.
  Each file is built as a program of its own, so many small files make the build slow.
- When the project keeps its tests in a `#[cfg(test)]` module beside the code, put them there, and call only `pub` items.
- Test a program without a `lib.rs` by running it: `env!("CARGO_BIN_EXE_<name>")` gives its path.
- Put helpers that several test files share in `tests/<subject>/mod.rs`: cargo does not run a subdirectory as a test.

## Table tests

Write cases that share setup and check as one table, and name the case in the assertion:

```rust
#[test]
fn adds_numbers_of_either_sign() {
    let cases = [
        ("positive", 2, 3, 5),
        ("negative", -1, -2, -3),
    ];
    for (name, a, b, want) in cases {
        assert_eq!(add(a, b), want, "{name}");
    }
}
```

## Assertions

- Check which error came with `assert!(matches!(result, Err(LoadError::Malformed { line: 3 })))`.
- Compare floats within a tolerance, such as `(got - want).abs() < 1e-9`.
- For setup that can fail, let the test return a `Result` and use `?`.

## Isolation

- Tests in one file run at the same time in one process, and share its environment variables and working directory.
  Pass such values in as parameters instead of changing them.
- Put temporary files in `tempfile::tempdir()` when the project has the `tempfile` crate.
  Otherwise use a directory named after the test under `env!("CARGO_TARGET_TMPDIR")`:
  delete what an earlier run left there, make it anew, and remove it at the end.
  Cargo sets that path only for the tests in `tests/`.

## Time

- Test tokio code that waits with `#[tokio::test(start_paused = true)]`, when the project has tokio's `test-util` feature.
  The clock then jumps ahead whenever every task is waiting.
