package policy

import "github.com/hejinhui2018/warrantyflow-01/domain"

type Catalog struct {
	items map[domain.ProductID]domain.WarrantyPolicy
}

func NewCatalog(items []domain.WarrantyPolicy) *Catalog {
	c := &Catalog{items: map[domain.ProductID]domain.WarrantyPolicy{}}
	for _, p := range items {
		c.items[p.ProductID] = p
	}
	return c
}
func (c *Catalog) Get(id domain.ProductID) (domain.WarrantyPolicy, bool) {
	p, ok := c.items[id]
	return p, ok
}
