---
name: code-quality
description: Rules for code and its comments in every language — boundaries, abstraction, naming, function length, errors, files, docstrings, comments, and checks before you are done. Load before editing code.
---

# Code Quality Skill

Load `prose` first; it says how to write the text of a comment.
A project's own `CLAUDE.md` wins over any rule here.

## Boundaries

- Validate outside data where it enters, and only there:
  user input, command-line arguments, config files, network responses, output of other processes and input from an agent.
- Trust everything inside: never check again what a type, a constructor or a caller already guarantees.
- Make the signature strict, so that wrong use is hard to write.
  Give neighboring parameters that a caller could swap types of their own, or make the call name them.
  A harmless pair, such as `(int x, int y)`, is no finding.
  Replace a boolean parameter that picks between two behaviors with two functions or an enum.
  Wrong use is the caller's fault: write no guard and no test for it, in public APIs too.
- Leave existing guards your change does not touch as they are.

## Errors

- When outside data is malformed or a dependency is unavailable, return or raise an error the caller can act on.
  Never swallow it.
- Let other errors pass through.
  Wrap one only when a caller uses the added context, or when it leaves an API that promises its own error types.
  A wrap keeps the original error.
- Never add a check for a state that cannot happen.
  Where the language forces a branch for one, such as after a switch over a closed set, panic or raise there.
- Fix a defect where it starts.
  When your own logic gives an invalid result, such as a NaN, find the cause; add no check that tolerates it.

## Abstraction

- Don't extract a helper, interface or config knob until two call sites need it.
  A test that would otherwise be slow or random counts as the second, such as one that waits out a timeout.
  Splitting a function that does too much needs no second call site.
- Don't design for a requirement nobody has asked for.
- When you change internal code, change its call sites in the same change.
  Keep no old version beside the new one: no compatibility shim, no flag that switches back, no `_old` or `_v2` copy.
- Delete the code your change leaves unused, and no other.
- Finish the piece you are on before you start the next.

## Names

- A reader can tell from the name alone what a function, type or file does.
  Say what it does and to what, such as `find_frost_nights_in_temperature_log`.
- Write whole words.
  Abbreviate only a domain term the codebase already defines.
- If no precise name fits a function, it does too much: split it.
- Never name a file, module or package `utils`, `helpers`, `common` or `misc`.
  Name it for its subject.

## Functions and files

- When a function you add or change is longer than 60 lines, split it if each part can get a precise name.
  If the parts cannot be named, as in a long table or a flat `switch`, keep it whole.
  When the cases of a long `switch` do work, keep the `switch` and move that work into named functions.
  Never replace it with a map to shorten it.
- Give each file one subject.
  Put new code in the file that has its subject, and create a file only when none does.
- Leave long functions and files your change does not touch as they are.

## Docstrings

A docstring is the comment that documents a function, type, constant, file or package.
Name, signature and docstring together tell the reader everything needed to use the code right.

- Every function, type and file has one, exported or not, and so does every exported constant.
  A group of constants may share one.
- Give a field, a property or a member of a group its own only when its name and type do not explain it,
  such as "`end` is never before `start`".
- A test function or test class has none: its name is enough.
- A member that inherits a docstring from an interface or a base has none of its own, unless it adds behavior.
- Start a function's docstring with a verb in the third person, such as "Returns" or "Loads".
  For a yes-or-no result, write "Reports whether …".
- Say what goes in, what comes out and what changes, as far as the name and signature do not.
  Write it in sentences, never as a list of parameters, results or errors.
- Say what the caller must provide, such as "a whole number above zero".
  Never say how the function can fail.
- For a type, say what an instance represents and what always holds for it.
- For a file, say enough that a reader can tell whether it is the right one.
- For a package, say what it is for and what it offers.
- Never say how the code works: no steps, no helpers.
  If the body can be rewritten with the same behavior and the docstring still holds, it is right.
- Name no other symbol, package, tool or process.
  Allowed: the symbol itself, its signature, a type's members, a standard-library constant,
  and a standard-library or language contract it satisfies.
- When a docstring passes 10 lines, cut every line that says how.
  If it is still that long, split the function.
- When you change a function whose docstring breaks these rules, rewrite the docstring.

## Comments inside a function

- Default to none.
  Write one only for a reason the code cannot show:
  a hidden constraint, a workaround for a specific bug, or behavior that would surprise a reader.
- Never say what the code does: split it into well-named functions instead.

## All comments

- Never say who calls the code or how another package in the repository behaves.
  A comment inside a function may name a constraint from outside the repository, such as a rule of the operating system.
- Put a comment on its own line, above the code it describes.
- Leave out history, measurements, rejected alternatives, and the current task, ticket or requester.
- Delete commented-out code.
- When you suppress a compiler or lint warning, name the rule and the reason, for one line only.
  Put the suppression where the tool reads it, also at the end of the line, such as `# noqa: BLE001`.

## Logging

- Say what the message is about, such as "Uploading rainfall from station 42".

## Before you are done

- Build, test and lint with the project's own commands, and format the files you changed, no others.
- Fix what fails, and never skip or disable a failing test.
  If the fix goes beyond the task, stop and report it.
- When a fix for a lint or review finding would make the code harder to read,
  keep the better code and answer with the reason.
  For a lint, give the reason in a suppression.
  Never loosen a rule or a threshold to pass.
- Never pipe these commands to `grep`, `head` or `tail`: the pipe hides a failure.
- If a tool is missing, say which step you left out.
  Never add a dependency or change the lockfile to make a check run.
