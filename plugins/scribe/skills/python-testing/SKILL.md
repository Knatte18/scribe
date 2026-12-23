---
name: python-testing
description: Python rules on top of testing, for pytest — parametrized tests, fixtures, DataFrames. Load before writing or reviewing Python tests.
---

# Python Testing Skill

Load `testing` first.

## Layout

- Use pytest, with plain `assert` and test functions, unless the project has another test framework.
  Write a test class only to share fixtures.
- Mirror the source tree under `tests/`: `src/foo/bar.py` is tested in `tests/foo/test_bar.py`.
- Share setup through `@pytest.fixture`, and look in `conftest.py` for an existing fixture first.
  Give a fixture a wider scope than one function only when its setup is slow.

## Table tests

Write cases that share setup and check with `parametrize`:

```python
@pytest.mark.parametrize("input_value, expected", [
    (0, "zero"),
    (1, "one"),
    (-1, "negative"),
])
def test_classifies_number_by_sign(input_value, expected):
    assert classify(input_value) == expected
```

## Assertions

- Compare floats with `pytest.approx`.
- Expect an exception with `pytest.raises(ValueError, match="...")`.
- Compare DataFrames with `pd.testing.assert_frame_equal` and arrays with `np.testing.assert_allclose`.

## Data

- Write a small DataFrame in the test itself instead of loading a file.
- Put temporary files in `tmp_path`.
