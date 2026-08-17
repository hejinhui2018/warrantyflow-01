package parts

import (
	"github.com/hejinhui2018/warrantyflow-01/domain"
	"testing"
)

func TestReserve(t *testing.T) {
	i := NewInventory()
	i.Add("p1", 5)
	r, err := i.Reserve("j1", "p1", 3)
	if err != nil || r.Quantity != 3 || i.Available("p1") != 2 {
		t.Fatal("reserve")
	}
	_ = domain.ClaimOpen
}
