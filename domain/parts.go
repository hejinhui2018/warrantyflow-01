package domain

type PartReservation struct {
	JobID    JobID
	PartID   PartID
	Quantity int
	Consumed int
}

func (r PartReservation) Remaining() int {
	if r.Quantity <= r.Consumed {
		return 0
	}
	return r.Quantity - r.Consumed
}
