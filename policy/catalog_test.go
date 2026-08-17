package policy

import (
	"github.com/hejinhui2018/warrantyflow-01/domain"
	"testing"
	"time"
)

func TestEligible(t *testing.T) {
	now := time.Now()
	p := domain.WarrantyPolicy{ValidFor: 24 * time.Hour}
	if !Eligible(p, domain.Purchase{PurchasedAt: now.Add(-time.Hour)}, now) {
		t.Fatal("eligible")
	}
}
