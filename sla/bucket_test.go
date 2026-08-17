package sla

import (
	"testing"
	"time"
)

func TestBucket(t *testing.T) {
	if Bucket(time.Hour) != "urgent" {
		t.Fatal("bucket")
	}
}
