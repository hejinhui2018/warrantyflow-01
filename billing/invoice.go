package billing

import "github.com/hejinhui2018/warrantyflow-01/domain"

func Build(claim domain.ClaimID, charges []domain.Charge) domain.Invoice {
	return domain.Invoice{ClaimID: claim, Charges: charges, Total: Total(charges)}
}
