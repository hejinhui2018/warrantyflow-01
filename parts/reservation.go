package parts

import "github.com/hejinhui2018/warrantyflow-01/domain"

func (i *Inventory) Reserve(job domain.JobID, id domain.PartID, n int) (domain.PartReservation, error) {
	i.mu.Lock()
	defer i.mu.Unlock()
	if i.available[id] < n {
		return domain.PartReservation{}, domain.ErrInsufficientPart
	}
	i.available[id] -= n
	return domain.PartReservation{JobID: job, PartID: id, Quantity: n}, nil
}
