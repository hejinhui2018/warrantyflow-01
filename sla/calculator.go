package sla

import (
	"github.com/hejinhui2018/warrantyflow-01/domain"
	"time"
)

func ActiveDuration(c domain.Claim, now time.Time) time.Duration {
	end := c.End(now)
	if !end.After(c.OpenedAt) {
		return 0
	}
	paused := time.Duration(0)
	for _, p := range merge(normalized(c.Pauses, c.OpenedAt, end)) {
		paused += p.End.Sub(p.Start)
	}
	active := end.Sub(c.OpenedAt) - paused
	if active < 0 {
		return 0
	}
	return active
}
