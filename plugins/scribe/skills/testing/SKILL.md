---
name: testing
description: Rules for tests in every language — what to test, how much, assertions, time, isolation, fakes. Load before writing or reviewing tests.
---

# Testing Skill

Load `code-quality` first.
A project's own `CLAUDE.md` wins over any rule here, such as a cap on the number of tests.

## What to test

- Test what the code is for, with a few broad tests.
- Give a single case a row or a test of its own only when it has failed before,
  or when a mistake there is costly, such as lost data.
  Any other case is caught by a broad test or goes untested.
- When you review, report a missing test only for such a case.
- Write cases that share setup and check as rows in one table test, not as tests of their own.
- Test through the public surface: the exported API, the CLI or the files other code reads.
  Never export a symbol only for a test.
  Behavior the public surface cannot reach is dead code, or belongs in a module of its own.
- Write no test for wrong use, for input the type system rules out,
  or for the layout and wording of output only people read.
- When code that does I/O also makes hard decisions, move the decisions into a module without I/O and test them there.

## When a change alters what the code does

- Find the tests that reach that behavior before you write any.
- Sort what they assert: still true, changed, or gone.
  Leave the first, rewrite the second and delete the third in the same change.
- The tests should read as if written for the code as it is now, not as the old tests with new ones beside them.
- Put a case that needs a test in the test that covers its area, as a row or an assertion.
  Add a new test only when none covers the area.
- When you fix a bug, add the case that would have caught it the same way.

## When the task is to clean up tests

- Leave the production code alone, but delete code that only the tests used.
- Keep a narrow test only when it alone guards a costly mistake.
  Delete the others, also when nothing replaces them.
  That a case failed once is no reason by itself to keep its test.
- Extend the broad test and delete the narrow ones in the same change.
- For each costly mistake the tests must guard, break that line, see a test fail, and restore the line.
- List each removed test in the change description, with the test that now covers it or why it needs none.

## Assertions

- Assert the exact value, shape or side effect: `result == "valid"`.
- For an error, check its type and the part a caller acts on, such as the line number, never the whole message.
- Take the expected value from a literal, a worked example or the spec.
  Never compute it with the code under test or the same formula: such a test always passes.

## Time and isolation

- Depend on no real clock, randomness or live service.
  Freeze the clock, seed the randomness, and use a local instance that the test controls.
- Pass a timeout, interval or clock in as a parameter or option, never through a global, and shorten it in the test.
- Wait for a signal from the code, such as a callback.
  Poll with a deadline only when there is no signal, and never sleep for a fixed time.
- Let every test pass alone, in any order and beside the others.
  When a test changes state the whole process shares, restore it and don't run the test in parallel.
- Put temporary files in the test framework's own temporary directory, and leave its removal to the framework.
  When it has none, make a new one under the system's and remove it.
- Remove every other file, socket and process the test made.

## Fakes

- Use the project's real code.
  Fake only a slow or outside dependency, and prefer a small working fake to a mocking framework.
- Run the real tool when it runs on the test machine, such as git or a compiler.
  Never replace it with recorded output: a later change makes the recording wrong, and the test still passes.
- A test may generate its own data, such as the input to an algorithm.
- Assert on calls only for an outside dependency, never for the project's own code.

## Setup and names

- Use the test framework and the fixtures the project already has.
- Let a test's name read as a sentence of what is expected.
  A row in a table may name only its case.

## Test first

When the task asks for TDD, write the test and see it fail before you write the code.
Write the least code that passes, then clean up.
