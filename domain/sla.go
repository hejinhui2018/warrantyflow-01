package domain

import "time"

type Pause struct {
	Reason string
	Start  time.Time
	End    time.Time
}

func (p Pause) Valid() bool { return p.End.After(p.Start) }

type SLAResult struct {
	ClaimID  ClaimID
	Active   time.Duration
	Limit    time.Duration
	Breached bool
}
