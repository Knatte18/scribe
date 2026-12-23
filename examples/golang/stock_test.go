// stock_test.go covers loading a stock file, asking for a quantity and reserving it.

package warehouse_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	warehouse "github.com/Knatte18/scribe/examples/golang"
)

// TestStock follows one stock from its file through a reservation.
func TestStock(t *testing.T) {
	t.Parallel()
	stock, err := warehouse.Load(writeStockFile(t, "BOLT-8,120\nNUT-8,0\n"))
	if err != nil {
		t.Fatalf("Load() error = %v; want nil", err)
	}

	assertLeft(t, stock, "BOLT-8", 120)
	assertLeft(t, stock, "NUT-8", 0)
	assertLeft(t, stock, "WASHER-8", 0)

	want := warehouse.Reservation{Product: "BOLT-8", Quantity: 100}
	if got := stock.Reserve("BOLT-8", 100); !reflect.DeepEqual(got, want) {
		t.Errorf("Reserve(BOLT-8, 100) = %+v; want %+v", got, want)
	}
	assertLeft(t, stock, "BOLT-8", 20)
}

// TestLoad_Failure covers the files that give no stock.
func TestLoad_Failure(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		content string
		want    string
	}{
		{
			"NoComma", "NUT-8,40\nBOLT-8\n",
			`, line 2: expected a product code and a whole quantity separated by a comma, got "BOLT-8"`,
		},
		{
			"NoProduct", ",120\n",
			`, line 1: expected a product code and a whole quantity separated by a comma, got ",120"`,
		},
		{
			"FractionalQuantity", "BOLT-8,1.5\n",
			`, line 1: expected a product code and a whole quantity separated by a comma, got "BOLT-8,1.5"`,
		},
		{
			"NegativeQuantity", "BOLT-8,-1\n",
			`, line 1: expected a product code and a whole quantity separated by a comma, got "BOLT-8,-1"`,
		},
		{
			"SignedQuantity", "BOLT-8,+5\n",
			`, line 1: expected a product code and a whole quantity separated by a comma, got "BOLT-8,+5"`,
		},
		{
			"RepeatedProduct", "BOLT-8,120\nBOLT-8,5\n",
			", line 2: product BOLT-8 is already listed",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			path := writeStockFile(t, tt.content)
			_, err := warehouse.Load(path)
			if err == nil || err.Error() != path+tt.want {
				t.Errorf("Load(%q) error = %v; want %s", tt.content, err, path+tt.want)
			}
		})
	}

	t.Run("MissingFile", func(t *testing.T) {
		t.Parallel()
		_, err := warehouse.Load(filepath.Join(t.TempDir(), "missing.txt"))
		if !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("Load(missing.txt) error = %v; want %v", err, fs.ErrNotExist)
		}
	})
}

// writeStockFile returns the path of a new file with the given content, which lasts as long as the test.
func writeStockFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "stock.txt")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// assertLeft fails the test unless stock holds exactly quantity of product.
func assertLeft(t *testing.T, stock *warehouse.Stock, product string, quantity int) {
	t.Helper()
	if !stock.Has(product, quantity) {
		t.Errorf("Has(%s, %d) = false; want true", product, quantity)
	}
	if stock.Has(product, quantity+1) {
		t.Errorf("Has(%s, %d) = true; want false", product, quantity+1)
	}
}
