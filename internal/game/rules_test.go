package game

import (
	"cosmic/api"
	"google.golang.org/protobuf/proto"
	"testing"
)

func TestMoves(t *testing.T) {
	s := New(&api.Room{Players: []string{"a", "b"}})
	for _, m := range [][2]string{{"b", "scan"}, {"a", "skip"}} {
		before := proto.Clone(s)
		if Move(s, m[0], m[1]) == nil || !proto.Equal(before, s) {
			t.Fatal("invalid move changed game")
		}
	}
	if Move(s, "a", "scan") != nil || s.Ships[0].Signals != 1 || s.Ships[0].Energy != 0 {
		t.Fatal(s)
	}
	if Move(s, "b", "charge") != nil || Move(s, "a", "scan") == nil || s.Turn != 2 {
		t.Fatal(s)
	}
	s.Ships[0].Energy = 6
	s.Ships[0].Signals = 3
	if Move(s, "a", "scan") != nil || s.Winner != "a" || Move(s, "b", "charge") == nil {
		t.Fatal(s)
	}
}
