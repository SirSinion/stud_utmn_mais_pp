package domain

import (
	"strings"
	"testing"
)

func TestPlayerName(t *testing.T) {
	for _, name := range []string{"  ", "x\x00", strings.Repeat("я", 33)} {
		if _, err := NewPlayer("id", name); err != ErrName {
			t.Errorf("accepted %q", name)
		}
	}
	name := strings.Repeat("я", 32)
	player, err := NewPlayer("id", " "+name+" ")
	if err != nil || player.Name != name {
		t.Fatalf("player %v, error %v", player, err)
	}
}
