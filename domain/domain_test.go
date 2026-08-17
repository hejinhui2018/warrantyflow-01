package domain

import "testing"

func TestPartReservationRemaining(t *testing.T) {
	r := PartReservation{Quantity: 5, Consumed: 2}
	if r.Remaining() != 3 {
		t.Fatalf("remaining=%d", r.Remaining())
	}
}
