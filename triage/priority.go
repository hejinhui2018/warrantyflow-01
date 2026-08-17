package triage

func Priority(safetyRisk bool, daysWaiting int, repeat bool) int {
	score := daysWaiting * 5
	if safetyRisk {
		score += 60
	}
	if repeat {
		score += 20
	}
	if score > 100 {
		return 100
	}
	return score
}
