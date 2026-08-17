package storage

import "testing"

func TestMemoryCopiesBytes(t *testing.T) {
	m := NewMemory()
	v := []byte("a")
	m.Put("k", v)
	v[0] = 'b'
	got, _ := m.Get("k")
	if string(got) != "a" {
		t.Fatal("alias")
	}
}
