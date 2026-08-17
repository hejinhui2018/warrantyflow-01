package testfixture

import (
	"github.com/hejinhui2018/warrantyflow-01/domain"
	"time"
)

func Claim(id string, opened time.Time) domain.Claim {
	return domain.Claim{ID: domain.ClaimID(id), Status: domain.ClaimOpen, OpenedAt: opened, SLA: 48 * time.Hour}
}
