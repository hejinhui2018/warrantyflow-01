package billing

import "github.com/hejinhui2018/warrantyflow-01/domain"

func Total(charges []domain.Charge) domain.Money {
	var n domain.Money
	for _, c := range charges {
		n += c.Amount
	}
	return n
}
