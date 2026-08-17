package parts

import (
	"github.com/hejinhui2018/warrantyflow-01/domain"
	"sync"
)

type Inventory struct {
	mu        sync.Mutex
	available map[domain.PartID]int
}

func NewInventory() *Inventory { return &Inventory{available: map[domain.PartID]int{}} }
func (i *Inventory) Add(id domain.PartID, n int) {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.available[id] += n
}
func (i *Inventory) Available(id domain.PartID) int {
	i.mu.Lock()
	defer i.mu.Unlock()
	return i.available[id]
}
