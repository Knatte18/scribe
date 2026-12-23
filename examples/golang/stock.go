// Package warehouse keeps track of how much of each product is in stock.
// It loads the stock from a text file, answers whether a quantity is left, and reserves products.
package warehouse

import (
	"bufio"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
)

// Stock holds the quantity left of each product, by product code.
// The zero value is not usable.
// Stock is not safe for concurrent use without external synchronization.
type Stock struct {
	quantities map[string]int
}

// Reservation is a quantity of one product that has been taken out of the stock.
type Reservation struct {
	Product  string
	Quantity int
}

// Load returns the stock listed in the text file at path.
// Each line holds one item, a product code and a whole quantity separated by a comma, such as "BOLT-8,120",
// and no product is listed twice.
func Load(path string) (*Stock, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	quantities := make(map[string]int)
	scanner := bufio.NewScanner(file)
	for lineNumber := 1; scanner.Scan(); lineNumber++ {
		product, quantity, err := parseItem(scanner.Text())
		if err != nil {
			return nil, fmt.Errorf("%s, line %d: %w", path, lineNumber, err)
		}
		if _, listed := quantities[product]; listed {
			return nil, fmt.Errorf("%s, line %d: product %s is already listed", path, lineNumber, product)
		}
		quantities[product] = quantity
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}

	slog.Info("loaded stock", "path", path, "products", len(quantities))
	return &Stock{quantities: quantities}, nil
}

// parseItem returns the product code and the quantity that a line such as "BOLT-8,120" holds.
func parseItem(line string) (string, int, error) {
	product, quantityText, _ := strings.Cut(line, ",")
	count, err := strconv.ParseUint(quantityText, 10, strconv.IntSize-1)
	if product == "" || err != nil {
		return "", 0, fmt.Errorf("expected a product code and a whole quantity separated by a comma, got %q", line)
	}
	return product, int(count), nil
}

// Has reports whether at least quantity of product is in stock.
// A product that was never listed counts as sold out.
func (s *Stock) Has(product string, quantity int) bool {
	return s.quantities[product] >= quantity
}

// Reserve takes quantity of product out of the stock and returns the reservation.
// The stock must hold at least that quantity.
func (s *Stock) Reserve(product string, quantity int) Reservation {
	s.quantities[product] -= quantity
	return Reservation{Product: product, Quantity: quantity}
}
