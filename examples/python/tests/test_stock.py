"""Tests for loading a stock file, asking for a quantity and reserving it."""

import re
from pathlib import Path

import pytest

from stock import Reservation, Stock


def test_reserving_lowers_what_is_left(tmp_path: Path) -> None:
    path = tmp_path / "stock.txt"
    path.write_text("BOLT-8,120\nNUT-8,0\n", encoding="utf-8")
    stock = Stock.load(path)

    assert stock.has("BOLT-8", 120) is True
    assert stock.has("BOLT-8", 121) is False
    assert stock.has("NUT-8", 1) is False
    assert stock.has("WASHER-8", 1) is False

    assert stock.reserve("BOLT-8", 100) == Reservation(product="BOLT-8", quantity=100)
    assert stock.has("BOLT-8", 20) is True
    assert stock.has("BOLT-8", 21) is False


@pytest.mark.parametrize("content, expected", [
    (
        "NUT-8,40\nBOLT-8,-1\n",
        'line 2: expected a product code and a whole quantity separated by a comma, got "BOLT-8,-1"',
    ),
    ("BOLT-8,120\nBOLT-8,5\n", "line 2: product BOLT-8 is already listed"),
])
def test_malformed_line_is_named_by_its_number(tmp_path: Path, content: str, expected: str) -> None:
    path = tmp_path / "stock.txt"
    path.write_text(content, encoding="utf-8")

    with pytest.raises(ValueError, match=rf"^{re.escape(f'{path}, {expected}')}\Z"):
        Stock.load(path)
