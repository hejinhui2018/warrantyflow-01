package reports

import (
	"github.com/hejinhui2018/warrantyflow-01/domain"
	"github.com/hejinhui2018/warrantyflow-01/sla"
)

type Service struct{ SLA *sla.Service }

func (s Service) BreachReport(claims []domain.Claim) []BreachRow { return Breaches(claims, s.SLA) }
