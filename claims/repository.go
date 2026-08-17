package claims

import (
	"github.com/hejinhui2018/warrantyflow-01/domain"
	"sync"
)

type Repository struct {
	mu    sync.RWMutex
	items map[domain.ClaimID]domain.Claim
}

func NewRepository() *Repository          { return &Repository{items: map[domain.ClaimID]domain.Claim{}} }
func (r *Repository) Save(c domain.Claim) { r.mu.Lock(); defer r.mu.Unlock(); r.items[c.ID] = c }
func (r *Repository) Get(id domain.ClaimID) (domain.Claim, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	c, ok := r.items[id]
	return c, ok
}
func (r *Repository) List() []domain.Claim {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]domain.Claim, 0, len(r.items))
	for _, c := range r.items {
		out = append(out, c)
	}
	return out
}
