---
name: python-comments
description: Docstring and inline comment rules for Python. Use when writing Python comments.
---

# Comments and Documentation Skill

**Load `scribe:code-quality` first — its Comments section is the language-agnostic base.**

Guidelines for docstrings and comments in Python.
The goal is **readable code** — a developer understands what a module does without tracing the implementation.

---

## Module docstrings

- Every module has one: in Python the file header is the module-level docstring.
  See `scribe:code-quality`'s Comments section for what it holds.
- Follows the same triple-quote placement as function docstrings (see below): the opening `"""` alone on its own line, text starting on the next line.

## Function docstrings — Google style

- Every function, method and class has a docstring, private helpers included.
  A method that overrides a documented base method inherits that docstring,
  and gets its own only when it adds behavior beyond the base contract.
- Use **Google-style** docstrings.
- **Multi-line docstrings start the text on the line after the opening `"""`**, never on the same line.
- A docstring that says everything in one sentence stays on one line: `"""Return True if x is positive."""`
- **Never write a one-liner that restates the function name.** `def load_data` does not need `"""Load data."""`.
  Say what the name leaves open: which data, and in what shape.
- The docstring says WHAT, as far as the name and signature do not already say so:
  1. What the function does at the domain level — not "checks the sensor" but "finds the hours when an iced-up wind gauge reported calm weather".
  2. What it returns — the structure, columns, or shape of the output.
  3. What it changes.
- The signature shows no raise, so the docstring may name a failure correct use can meet, such as a missing file.
- It never says HOW, and never names a caller.
  When a function's steps need explaining, decompose it into named functions.
- Include `Args:` when parameters carry domain meaning not obvious from the name (e.g., `calm_threshold`, `lapse_rate`, `mast_height`).
- Include `Returns:` when the return value is a complex structure (DataFrame with specific columns, tuple, dict).

**Example** — parses outside text, so it names the failure:

```python
def _parse_size(text: str) -> int:
    """
    Returns the bytes text names: a whole number above zero, optionally followed by KiB, MiB, GiB or TiB.
    Raises ValueError for any other text.
    """
```

**Example** — `Args:` and `Returns:` carry the domain meaning and the output structure:

```python
def build_wind_rose(observations, calm_threshold):
    """
    Tells how often the wind at one station blows from each compass direction.

    Args:
        observations: one or more pairs of bearing in degrees and speed in metres per second.
        calm_threshold: speed below which the wind counts as having no direction.

    Returns:
        dict that maps "N", "NE", "E", "SE", "S", "SW", "W" and "NW" to their shares of the observations.
        The key "calm" holds the remaining share, so the values add up to 1.
    """
```

### Class docstrings

- Document the class's purpose and list key instance variables with their meaning.
- Domain-specific abbreviations are acceptable in variable names when the docstring defines them (e.g., `max_rh` — the day's highest relative humidity).

```python
class GaleWarning:
    """
    A gale warning that one weather station has raised.
    Once lifted, it never comes back into force.

    Instance variables:
        station_id: the station whose wind gauge set the warning off.
        raised_at: when the warning came into force, in UTC.
        lifted_at: when it ended, in UTC, or None while it is in force.
        peak_gust: strongest gust since raised_at, in metres per second.
    """
```

## Section dividers

- In longer modules (200+ lines), use docstring-style section dividers to separate logical groups:

```python
""" FUNCTIONS FOR DATA LOADING """
```

## Inline comments — narrate the reasoning

Inline comments explain the domain reasoning behind a non-obvious step, so a reader can follow the logic without deciphering the code.

- Use an inline comment on a step that isn't self-evident from the code alone — not on every step.
  A function with 5 logical steps does not need 5 comments;
  it needs one wherever the domain reasoning isn't already obvious from well-named identifiers.
- Write in natural language: "Pressure near sea level drops 1 hPa per 8 metres, so stations compare only at sea level."

**Example:**

```python
# In strong sun, the thermometer housing overheats without its fan, so it reads warmer than the air.
if solar_radiation > 800 and not fan_running:
    air_temperature = None
```

## Line-wrap style

Raw Python docstrings preserve literal newlines, so tools like `help()`, `pydoc`, and IDE tooltips display sentence-per-line text as short lines rather than reflowing it into one paragraph.
This is a display difference only — the text stays fully readable,
and the addressing/diff-locality benefit holds regardless of how it renders.
See `prose`'s Line-breaks rule for the full rule.

**Example:**

```python
"""
Restarts the station and sets its clock to UTC.
Readings it has not yet uploaded are lost,
but the day's rainfall total survives.
"""
```
