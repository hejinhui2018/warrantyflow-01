package triage

type Decision struct {
	Priority int
	Team     string
}

func Decide(category string, safety bool, days int, repeat bool) Decision {
	return Decision{Priority: Priority(safety, days, repeat), Team: Team(category)}
}
