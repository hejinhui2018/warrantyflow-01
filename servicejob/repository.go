package servicejob

import (
	"github.com/hejinhui2018/warrantyflow-01/domain"
	"sync"
)

type Repository struct {
	mu    sync.Mutex
	items map[domain.JobID]domain.ServiceJob
}

func NewRepository() *Repository               { return &Repository{items: map[domain.JobID]domain.ServiceJob{}} }
func (r *Repository) Save(j domain.ServiceJob) { r.mu.Lock(); defer r.mu.Unlock(); r.items[j.ID] = j }
func (r *Repository) Get(id domain.JobID) (domain.ServiceJob, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	j, ok := r.items[id]
	return j, ok
}
