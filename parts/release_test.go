package parts

import (
	"github.com/hejinhui2018/warrantyflow-01/domain"
	"testing"
)

func TestReleaseOnlyUnused(t *testing.T) {
	i := NewInventory()
	i.Release(domain.PartReservation{PartID: "p", Quantity: 5, Consumed: 2})
	if i.Available("p") != 3 {
		t.Fatal("release")
	}
}
