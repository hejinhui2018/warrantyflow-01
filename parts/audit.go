package parts

import "github.com/hejinhui2018/warrantyflow-01/domain"

func ReservationState(r domain.PartReservation) string {
	if r.Consumed >= r.Quantity {
		return "consumed"
	}
	if r.Consumed > 0 {
		return "partial"
	}
	return "reserved"
}
