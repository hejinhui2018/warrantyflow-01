package triage

import "testing"

func TestDecideSafety(t *testing.T) {
	d := Decide("battery", true, 1, false)
	if d.Team != "electrical" || d.Priority < 60 {
		t.Fatalf("%+v", d)
	}
}
