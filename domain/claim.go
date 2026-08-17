package domain

import "time"

type Claim struct {
	ID         ClaimID
	CustomerID CustomerID
	ProductID  ProductID
	Status     ClaimStatus
	OpenedAt   time.Time
	ClosedAt   time.Time
	SLA        time.Duration
	Pauses     []Pause
}

func (c Claim) End(now time.Time) time.Time {
	if !c.ClosedAt.IsZero() && c.ClosedAt.Before(now) {
		return c.ClosedAt
	}
	return now
}
