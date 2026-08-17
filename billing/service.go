package billing

import "github.com/hejinhui2018/warrantyflow-01/domain"

type Service struct{}

func (Service) Invoice(claim domain.ClaimID, charges []domain.Charge) domain.Invoice {
	return Build(claim, charges)
}
