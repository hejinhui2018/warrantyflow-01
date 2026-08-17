package servicejob

import (
	"github.com/hejinhui2018/warrantyflow-01/domain"
	"time"
)

func Complete(j domain.ServiceJob, at time.Time) domain.ServiceJob { j.CompletedAt = at; return j }
