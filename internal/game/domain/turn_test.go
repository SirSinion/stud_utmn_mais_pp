package domain

import (
	"reflect"
	"slices"
	"testing"
)

func TestTurnOrderAndHistory(t *testing.T) {
	players := []string{"a", "b", "c", "d"}
	s, err := New("room", players)
	if err != nil {
		t.Fatal(err)
	}
	for i := range 8 {
		player := players[i%len(players)]
		entry, err := s.Move(player, "charge")
		if err != nil {
			t.Fatal(err)
		}
		expected := int32(5)
		if i >= len(players) {
			expected = 6
		}
		if entry.Number != int32(i+1) || entry.Player != player || entry.Energy != expected || entry.Action != "charge" {
			t.Fatalf("unexpected turn %v", entry)
		}
		if s.Price < 1 || s.Price > 4 {
			t.Fatalf("invalid price %d", s.Price)
		}
	}
}

func TestRejectedScan(t *testing.T) {
	s, err := New("room", []string{"a", "b"})
	if err != nil {
		t.Fatal(err)
	}
	s.Price = 3
	before := *s
	before.Ships = slices.Clone(s.Ships)
	turn, err := s.Move("a", "scan")
	if err == nil || turn != nil || !reflect.DeepEqual(before, *s) {
		t.Fatal("rejected scan changed state or produced history")
	}
}
