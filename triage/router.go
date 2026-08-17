package triage

func Team(category string) string {
	switch category {
	case "battery", "electrical":
		return "electrical"
	case "screen", "housing":
		return "device"
	default:
		return "general"
	}
}
