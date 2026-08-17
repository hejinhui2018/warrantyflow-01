package testfixture

import (
	"github.com/hejinhui2018/warrantyflow-01/domain"
	"time"
)

func OverlapPauseClaim(base time.Time) domain.Claim {
	c := Claim("sample", base)
	c.Pauses = []domain.Pause{{Start: base.Add(10 * time.Hour), End: base.Add(13 * time.Hour)}, {Start: base.Add(12 * time.Hour), End: base.Add(15 * time.Hour)}}
	return c
}
