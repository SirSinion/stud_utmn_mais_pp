package domain

import (
	"reflect"
	"slices"
	"testing"
)

func TestMoves(t *testing.T) {
	s, err := New("room", []string{"a", "b"})
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range [][2]string{{"b", "scan"}, {"a", "skip"}} {
		before := *s
		before.Ships = slices.Clone(s.Ships)
		if _, err := s.Move(m[0], m[1]); err == nil || !reflect.DeepEqual(before, *s) {
			t.Fatal("invalid move changed game")
		}
	}
	if _, err := s.Move("a", "scan"); err != nil || s.Ships[0].Signals != 1 || s.Ships[0].Energy != 0 {
		t.Fatal(s)
	}
	if _, err := s.Move("b", "charge"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Move("a", "scan"); err != ErrEnergy || s.Turn != 2 {
		t.Fatal(s)
	}
	s.Ships[0].Energy = 6
	s.Ships[0].Signals = 3
	if _, err := s.Move("a", "scan"); err != nil || s.Winner != "a" {
		t.Fatal(s)
	}
	if _, err := s.Move("b", "charge"); err != ErrFinished {
		t.Fatal(err)
	}
}
