package main

import (
	"context"
	"testing"
)

func TestRun(t *testing.T) {
	if err := run(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
}
