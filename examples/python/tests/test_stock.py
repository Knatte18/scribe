"""
Tests for loading a stock file, asking for a quantity and reserving it.
"""

# Python packages
from pathlib import Path

import pytest

# Local packages
from stock import Reservation, Stock


def test_reserving_lowers_what_is_left(tmp_path: Path) -> None:
    """Follows one stock from its file through a reservation."""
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
    ("NUT-8,40\nBOLT-8\n", 'line 2: expected a product code and a whole quantity separated by a comma, got "BOLT-8"'),
    (",120\n", 'line 1: expected a product code and a whole quantity separated by a comma, got ",120"'),
    ("BOLT-8,1.5\n", 'line 1: expected a product code and a whole quantity separated by a comma, got "BOLT-8,1.5"'),
    ("BOLT-8,-1\n", 'line 1: expected a product code and a whole quantity separated by a comma, got "BOLT-8,-1"'),
    ("BOLT-8,١٢\n", 'line 1: expected a product code and a whole quantity separated by a comma, got "BOLT-8,١٢"'),
    ("BOLT-8,120\nBOLT-8,5\n", "line 2: product BOLT-8 is already listed"),
])
def test_malformed_line_is_named_by_its_number(tmp_path: Path, content: str, expected: str) -> None:
    """Covers each way a line can break the format."""
    path = tmp_path / "stock.txt"
    path.write_text(content, encoding="utf-8")

    with pytest.raises(ValueError) as raised:
        Stock.load(path)

    assert str(raised.value) == f"{path}, {expected}"


def test_missing_file_reaches_the_caller(tmp_path: Path) -> None:
    """Covers an error from reading the file."""
    with pytest.raises(FileNotFoundError):
        Stock.load(tmp_path / "missing.txt")
