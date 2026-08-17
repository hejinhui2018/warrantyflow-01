package billing

import "github.com/hejinhui2018/warrantyflow-01/domain"

func Tax(amount domain.Money, bps int) domain.Money {
	return domain.Money((int64(amount)*int64(bps) + 5000) / 10000)
}
