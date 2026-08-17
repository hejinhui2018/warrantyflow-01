package sla

import "time"

func Bucket(remaining time.Duration) string {
	if remaining <= 0 {
		return "breached"
	}
	if remaining <= 2*time.Hour {
		return "urgent"
	}
	if remaining <= 8*time.Hour {
		return "warning"
	}
	return "healthy"
}
