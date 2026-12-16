package lobby

import (
	"cosmic/api"
	"testing"
)

func TestHostLeaves(t *testing.T) {
	r := &api.Room{Players: []string{"a", "b", "c"}}
	if leave(r, "x") == nil || leave(r, "a") != nil || start(r, "a") == nil || start(r, "b") != nil {
		t.Fatal(r)
	}
	if leave(r, "b") == nil || join(r, "d") == nil {
		t.Fatal("roster changed after start")
	}
}
func TestCapacity(t *testing.T) {
	r := &api.Room{Players: []string{"a", "b", "c", "d"}}
	if join(r, "a") != nil || join(r, "e") == nil || len(r.Players) != 4 {
		t.Fatal(r)
	}
}
