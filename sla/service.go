package sla

import "github.com/hejinhui2018/warrantyflow-01/domain"

type Service struct{ clock Clock }

func NewService(clock Clock) *Service { return &Service{clock: clock} }
func (s *Service) Evaluate(c domain.Claim) domain.SLAResult {
	active := ActiveDuration(c, s.clock.Now())
	return domain.SLAResult{ClaimID: c.ID, Active: active, Limit: c.SLA, Breached: active > c.SLA}
}
