package parts

import "github.com/hejinhui2018/warrantyflow-01/domain"

func (i *Inventory) Release(r domain.PartReservation) {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.available[r.PartID] += r.Remaining()
}
