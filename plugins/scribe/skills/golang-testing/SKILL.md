---
name: golang-testing
description: Go rules on top of testing — table tests, parallel tests, fake time, helpers. Load before writing or reviewing Go tests.
---

# Go Testing Skill

Load `testing` first.

## Layout

- Use the standard `testing` package, and an assertion library only when the project already uses one.
- Put tests in `<name>_test.go` beside the code, in the external package `foo_test`.
  Use `export_test.go` only to let a test shorten an internal wait kept in a struct field, never in a package variable:
  it is compiled only with the tests, so the package itself exports nothing more.
- Put fixture files in `testdata/`.

## Table tests

Write cases that share setup and check as one table:

```go
func TestAddSumsNumbersOfEitherSign(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		a, b int
		want int
	}{
		{"Positive", 2, 3, 5},
		{"Negative", -1, -2, -3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := foo.Add(tt.a, tt.b); got != tt.want {
				t.Errorf("Add(%d, %d) = %d; want %d", tt.a, tt.b, got, tt.want)
			}
		})
	}
}
```

- Use `t.Error`, and `t.Fatal` only when the rest of the test needs what failed.
- Compare structs with `cmp.Diff` when the project already depends on go-cmp, otherwise with `reflect.DeepEqual`.

## Parallel tests and time

- Call `t.Parallel()` first in every test and subtest,
  unless it uses `t.Setenv`, `t.Chdir` or a fixture other tests change.
  Say why in a comment when a test is not parallel.
- Test code that waits, and has no duration to pass in, with `testing/synctest` (Go 1.25 and later).
  Its clock moves only while every goroutine in the bubble is blocked; real I/O and mutexes do not count as blocked.

## Helpers

- Call `t.Helper()` first in every helper.
- Clean up with `t.Cleanup`, never `defer`: a `defer` runs before the parallel subtests do.
- Put temporary files in `t.TempDir()`.
