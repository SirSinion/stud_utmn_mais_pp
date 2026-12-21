package domain

import (
	"testing"
)

func TestHostLeaves(t *testing.T) {
	r := &Room{Players: []string{"a", "b", "c"}}
	if r.Leave("x") == nil || r.Leave("a") != nil || r.Start("a") == nil || r.Start("b") != nil {
		t.Fatal(r)
	}
	if r.Leave("b") == nil || r.Join("d") == nil {
		t.Fatal("roster changed after start")
	}
}

func TestCapacity(t *testing.T) {
	r := &Room{Players: []string{"a", "b", "c", "d"}}
	if r.Join("a") != nil || r.Join("e") == nil || len(r.Players) != 4 {
		t.Fatal(r)
	}
}

func TestStartRetry(t *testing.T) {
	r := Room{Players: []string{"a"}}
	if r.Start("a") != ErrTooFew || r.Started {
		t.Fatal("started alone")
	}
	if err := r.Join("b"); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := r.Start("a"); err != nil {
			t.Fatal(err)
		}
	}
	if !r.Started || r.Start("b") != ErrHost {
		t.Fatal("unexpected host")
	}
}
