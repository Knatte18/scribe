---
name: code-quality
description: Strict, clean code guidelines, including comments and docstrings — naming, function length, abstraction, error handling, file organization, and comment content. Use before editing code.
---

# Code Quality Skill

Code and its comments are one craft.
Language-agnostic.
Pairs with `testing` (test structure) and `prose` (writing style for the comments this skill governs the content of).
Per-language skills (e.g. `golang-comments`) apply the Comments section below with language-specific mechanics — placement, docstring syntax, naming idioms.

---

## Validate at boundaries, trust everything internal

- Validate outside data at the trust boundary, and only there:
  user input, command-line arguments, config files, network responses, another process's output and an agent's input.
  Never re-validate an invariant already guaranteed by the type system, a constructor, or a caller.
- Let internal errors propagate.
  Wrap only where the call site acts on the added context, or where crossing an API boundary requires translation — never "just in case."
- Don't handle scenarios that can't happen.
  No fallback branch, no nil check, no default case for a state the code's own guarantees already rule out.
- No backwards-compatibility shims for internal code.
  No feature flags, no `_old`/`_v2` duplication — change the call sites.
  If something is unused, delete it.

## Abstraction discipline (YAGNI)

- Don't extract a helper, interface, or config knob until two real call sites need it,
  or the extraction is required to make the one call site correct.
  Splitting a function that does too much needs no second call site (see Function length, below).
- Three similar lines beat a premature abstraction.
- Don't design for a requirement that hasn't been asked for.
- No half-finished implementations.
  If scope grows mid-task, finish the current piece before starting the next.

## Naming

**The principle:** if a reader cannot tell what something does without opening it, it is not finished.

- Full, descriptive names.
  No abbreviations, except an established domain term already defined elsewhere in the codebase.
- Encode the operation and its inputs/outputs — not a generic verb.
  A reader should know what data is produced and from what inputs without reading the implementation.
  - Weak: `process_data`, `build_index`, `get_results`, `transform`, `run`, `handle`
  - Strong: `create_pressure_map_from_sensor_readings`, `find_frost_nights_in_temperature_log`
- Can't name it precisely on the first attempt?
  It's doing too much — split it.
- No file, module or package is named `utils`, `helpers`, `common`, `misc` or the like.
  Name it for the concept it owns.
  A function that fits no such file belongs beside its caller.

## Function length

- Consider a split when a function you add or change is longer than 60 lines.
  A lint or a reviewer may point at such a function.
  The answer is a split, or the reason its parts cannot be named;
  the count alone never blocks.
- What decides is whether the parts can be named, not the count:
  a long table or a flat `switch` can stay.
- Split by what each part does, so each gets a precise name and a docstring of its own.
  Cutting a function into `step1` and `step2` is no split.
- A docstring that has to list steps is a sign that the function needs a split, whatever its length.
- Leave long functions your change does not touch as they are.

## Errors and control flow

- Panic or raise for an impossible state only where the language forces a branch for it,
  such as after a switch over a closed set.
  Add no check to reach one.
- Fail informative on operational errors — malformed outside data, an unavailable dependency.
  Return or raise something the caller can act on, and never swallow one.
- No code path for something the code's own guarantees already prevent.
- Fix a defect at its source; don't band-aid the symptom.
  A NaN or similar invalid result from your own logic usually means an upstream bug — division by zero, an unhandled edge case — not a state to tolerate.
  Trace back and fix the defect;
  don't add a check that special-cases the invalid output as if it were expected.
  This is about bugs in your own logic, not boundary validation of untrusted external input — that's the separate rule above.
- Make the signature strict, so that wrong use is hard to write.
  Wrong use is the caller's fault: write no guard and no test for it in any API, public ones included.
  Leave existing guards your change does not touch as they are.

## File and module organization

- Prefer editing an existing file that owns the relevant concern over creating a new one.
- Split a file only when it holds two separate responsibilities.
- One file, one owning concept.

## Comments

**The principle:** a function's name, signature and docstring together tell a reader everything they need to know:
WHAT it does, and whether it is relevant to them.
HOW it does it never belongs there.

This section covers what a comment may contain;
see `prose` for how to write it — terse, no padding, no empty intensifiers, semantic line breaks.

### Docstrings

A docstring is the comment that documents a function, type, file or package, whatever the language calls it.

1. Every function, type and file has one, exported or not.
   A docstring the language's tooling inherits from an interface or base member counts as the member's own,
   unless the member adds behavior beyond that contract.
2. It says WHAT: what goes in, what comes out and what it changes,
   as far as the name and signature do not already say so.
   For a type, it says what an instance represents and what always holds for it.
   - What a caller must respect is stated as what goes in, such as "a whole number above zero",
     never as the exception, error or panic that breaking it gives.
   - It names a failure only when correct use can meet it,
     and the signature does not show it or the caller must tell it apart from other failures.
     The failure takes one short sentence.
     Parsing outside text that may be malformed is correct use.
3. It never says HOW: no steps, no order of work, no helper it calls.
4. It never names another package, tool or process, and never says who calls it.
   Nor does it name or compare with another symbol: no "unlike `X`", no "see also".
   The names it may use are its own, those in its signature, a type's own members, the error of a failure item 2 admits,
   and a standard-library or language contract it satisfies.
5. Its length follows from that.
   Look again at a docstring of more than 10 lines of text: it tells how, or the function does too much.
6. When code changes, a docstring that breaks these rules is cut to fit them, not updated and kept.
   Long comments in the surrounding code are no model for new ones.

**The test:** can the body of the function be rewritten, with the same behaviour, without touching the docstring?
If yes, the docstring says WHAT.
If the docstring has to change too, it says HOW.

History, measurements, rejected alternatives and incidents belong in no docstring.

**File headers** follow the same rules at file scope:
header and filename together let a reader decide whether this is the right file, without opening it.

**Package and module docs** follow them too: what the package is for and what it offers.
How its parts work together goes in a design doc, or nowhere when no reader needs it.

### Comments inside a function

Default to no comment;
names and structure carry the explanation.
Write one only when the WHY is non-obvious: a hidden constraint, a subtle invariant, a workaround for a specific bug, behavior that would surprise a reader.
Never comment WHAT the code does — refactor instead of narrating `for _, item := range items` as `// loop through items`.
Code that seems to need many comments is a signal to decompose it into well-named functions.

### Every comment

**No callers, no other packages.**
No comment, inline ones included, says who calls the code or how another package of the repository behaves.
An inline WHY may still state a constraint from outside the repository that forces this line,
such as a rule of the operating system or a tool.

**No end-of-line comments.**
Comments go on their own line, above the code they describe — never at the end of a code line.
An aligned end-of-line comment in a grouped block forces every sibling line to realign (and shows up in the diff) whenever one identifier's length changes;
an above-line comment avoids that.

Prohibited: commented-out code (delete it — version control has the history), edit-history comments ("added in v2"), referencing the current task/ticket/requester (belongs in the commit message), padding.
