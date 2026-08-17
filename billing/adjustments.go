package billing

import "github.com/hejinhui2018/warrantyflow-01/domain"

func Covered(amount domain.Money, covered bool) domain.Money {
	if covered {
		return 0
	}
	return amount
}
