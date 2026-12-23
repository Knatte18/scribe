---
name: python-code
description: Python rules on top of code-quality — docstrings, imports, logging, error wrapping. Load before writing or reviewing Python code.
---

# Python Code Skill

Load `code-quality` first.

## Docstrings

- The module docstring is the file header.
- Put a docstring of one sentence on one line.
  In a longer one, start the text on the line after the opening `"""`.
- Say what the type hints do not show, such as the columns of a DataFrame or the keys of a dict.
- In a class docstring, list the instance variables whose names do not explain them, under `Instance variables:`.

```python
def build_wind_rose(observations, calm_threshold):
    """
    Returns how large a share of the observations at one station the wind blew from each compass direction.
    Each observation is a pair of bearing in degrees and speed in metres per second,
    and a speed below calm_threshold has no direction.
    The keys are "N", "NE", "E", "SE", "S", "SW", "W", "NW" and "calm", and the values add up to 1.
    """
```

```python
class GaleWarning:
    """
    A gale warning that one weather station has raised.
    Once lifted, it never comes back into force.

    Instance variables:
        raised_at: when the warning came into force, in UTC.
        lifted_at: when it ended, in UTC, or None while it is in force.
        peak_gust: strongest gust since raised_at, in metres per second.
    """
```

## Imports

- Write three groups with a blank line between: the standard library, external packages, the project's own modules.
- Write no wildcard imports.

## Logging and errors

- Create one logger per module with `logging.getLogger(__name__)`.
  Set handlers and format once, where the program starts.
- When you wrap an error, use `raise ... from err`.
