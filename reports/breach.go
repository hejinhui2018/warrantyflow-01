package reports

import (
	"github.com/hejinhui2018/warrantyflow-01/domain"
	"github.com/hejinhui2018/warrantyflow-01/sla"
	"sort"
)

type BreachRow struct {
	ClaimID     domain.ClaimID
	ActiveHours float64
	LimitHours  float64
}

func Breaches(claims []domain.Claim, service *sla.Service) []BreachRow {
	out := []BreachRow{}
	for _, c := range claims {
		r := service.Evaluate(c)
		if r.Breached {
			out = append(out, BreachRow{ClaimID: c.ID, ActiveHours: r.Active.Hours(), LimitHours: r.Limit.Hours()})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ClaimID < out[j].ClaimID })
	return out
}
