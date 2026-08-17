package parts

import "github.com/hejinhui2018/warrantyflow-01/domain"

type Shortage struct {
	PartID    domain.PartID
	Requested int
	Available int
}

func (i *Inventory) Check(id domain.PartID, n int) *Shortage {
	a := i.Available(id)
	if a >= n {
		return nil
	}
	return &Shortage{PartID: id, Requested: n, Available: a}
}
