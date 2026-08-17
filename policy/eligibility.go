package policy

import (
	"github.com/hejinhui2018/warrantyflow-01/domain"
	"time"
)

func Eligible(p domain.WarrantyPolicy, purchase domain.Purchase, at time.Time) bool {
	return !at.Before(purchase.PurchasedAt) && at.Sub(purchase.PurchasedAt) <= p.ValidFor
}
