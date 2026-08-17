package config

import "testing"

func TestDefault(t *testing.T) {
	if Default().DefaultSLA <= 0 {
		t.Fatal("sla")
	}
}
