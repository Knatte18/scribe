"""
The products of a warehouse and how much is left of each, loaded from a text file.
"""

# Python packages
import logging
from dataclasses import dataclass
from pathlib import Path
from typing import Self

logger = logging.getLogger(__name__)


@dataclass(frozen=True)
class Reservation:
    """
    A quantity of one product that has been taken out of the stock.

    Instance variables:
        product: the product code.
        quantity: how much was taken, a whole number.
    """

    product: str
    quantity: int


class Stock:
    """
    What a warehouse has left of each product.

    Instance variables:
        _quantities: the quantity left, by product code.
    """

    def __init__(self, quantities: dict[str, int]) -> None:
        """Starts out with the given quantities, by product code."""
        self._quantities = dict(quantities)

    @classmethod
    def load(cls, path: Path) -> Self:
        """
        Returns the stock listed in a text file.
        Each line holds one item, a product code and a whole quantity separated by a comma, such as "BOLT-8,120",
        and no product is listed twice.
        Raises ValueError, naming the line number, for a line that breaks this, and OSError for an unreadable file.
        """
        quantities: dict[str, int] = {}
        with path.open(encoding="utf-8") as lines:
            for line_number, line in enumerate(lines, start=1):
                try:
                    product, quantity = _parse_item(line.rstrip("\n"))
                except ValueError as error:
                    raise ValueError(f"{path}, line {line_number}: {error}") from error
                if product in quantities:
                    raise ValueError(f"{path}, line {line_number}: product {product} is already listed")
                quantities[product] = quantity

        logger.info("Loaded %d products from %s", len(quantities), path)
        return cls(quantities)

    def has(self, product: str, quantity: int) -> bool:
        """
        Tells whether at least the given quantity of a product is in stock.
        A product that was never listed counts as sold out.
        """
        return self._quantities.get(product, 0) >= quantity

    def reserve(self, product: str, quantity: int) -> Reservation:
        """
        Takes a quantity of a product out of the stock and returns the reservation.
        The stock must hold at least that quantity.
        """
        self._quantities[product] = self._quantities.get(product, 0) - quantity
        return Reservation(product, quantity)


def _parse_item(line: str) -> tuple[str, int]:
    """
    Reads one line of a stock file, such as "BOLT-8,120".
    Raises ValueError for text of any other form.

    Returns:
        tuple of the product code and the quantity.
    """
    product, _, quantity = line.partition(",")
    if not product or not (quantity.isascii() and quantity.isdecimal()):
        raise ValueError(f'expected a product code and a whole quantity separated by a comma, got "{line}"')
    return product, int(quantity)
