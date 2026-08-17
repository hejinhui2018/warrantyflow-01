package claims

type Assignment struct {
	ClaimID string
	Team    string
	Agent   string
}

func RouteByPriority(priority int) string {
	if priority >= 80 {
		return "escalation"
	}
	if priority >= 40 {
		return "standard"
	}
	return "backlog"
}
