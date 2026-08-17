package claims

import (
	"github.com/hejinhui2018/warrantyflow-01/domain"
	"time"
)

type Service struct{ repo *Repository }

func NewService(repo *Repository) *Service { return &Service{repo: repo} }
func (s *Service) Open(c domain.Claim) {
	if c.OpenedAt.IsZero() {
		c.OpenedAt = time.Now().UTC()
	}
	c.Status = domain.ClaimOpen
	s.repo.Save(c)
}
func (s *Service) Transition(id domain.ClaimID, to domain.ClaimStatus, at time.Time) error {
	c, ok := s.repo.Get(id)
	if !ok {
		return domain.ErrNotFound
	}
	if !CanTransition(c.Status, to) {
		return domain.ErrInvalidTransition
	}
	c.Status = to
	if to.Terminal() {
		c.ClosedAt = at
	}
	s.repo.Save(c)
	return nil
}
