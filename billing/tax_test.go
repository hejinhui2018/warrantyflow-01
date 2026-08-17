package billing

import "testing"

func TestTax(t *testing.T) {
	if Tax(10000, 600) != 600 {
		t.Fatal("tax")
	}
}
