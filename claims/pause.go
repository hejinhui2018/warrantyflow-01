package claims

import (
	"github.com/hejinhui2018/warrantyflow-01/domain"
	"time"
)

func AddPause(c *domain.Claim, reason string, start, end time.Time) {
	if end.After(start) {
		c.Pauses = append(c.Pauses, domain.Pause{Reason: reason, Start: start, End: end})
	}
}
