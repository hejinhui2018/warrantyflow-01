package reports

import "github.com/hejinhui2018/warrantyflow-01/domain"

type Summary struct {
	Open     int
	Waiting  int
	Resolved int
	Breached int
}

func Count(claims []domain.Claim) Summary {
	var s Summary
	for _, c := range claims {
		if c.Status == domain.ClaimResolved {
			s.Resolved++
		} else if c.Status == domain.ClaimWaitingCustomer || c.Status == domain.ClaimWaitingPart {
			s.Waiting++
		} else {
			s.Open++
		}
	}
	return s
}
