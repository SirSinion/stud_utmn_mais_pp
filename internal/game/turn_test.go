package game

import (
	"testing"

	"cosmic/api"
	"google.golang.org/protobuf/proto"
)

func TestTurnOrderAndHistory(t *testing.T) {
	players := []string{"a", "b", "c", "d"}
	s := New(&api.Room{Id: "room", Players: players})
	for i := range 8 {
		player := players[i%len(players)]
		entry, err := playTurn(s, player, "charge")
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
	s := New(&api.Room{Players: []string{"a", "b"}})
	s.Price = 3
	before := proto.Clone(s)
	turn, err := playTurn(s, "a", "scan")
	if err == nil || turn != nil || !proto.Equal(before, s) {
		t.Fatal("rejected scan changed state or produced history")
	}
}
