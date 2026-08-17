package sla

import (
	"github.com/hejinhui2018/warrantyflow-01/domain"
	"time"
)

func Remaining(c domain.Claim, now time.Time) time.Duration {
	r := c.SLA - ActiveDuration(c, now)
	if r < 0 {
		return 0
	}
	return r
}
