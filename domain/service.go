package domain

import "time"

type ServiceJob struct {
	ID          JobID
	ClaimID     ClaimID
	Technician  string
	StartedAt   time.Time
	CompletedAt time.Time
}
