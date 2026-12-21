package domain

import (
	"errors"
	"strings"
	"unicode/utf8"
)

var ErrName = errors.New("name must contain 1–32 characters")

type Player struct {
	ID   string
	Name string
	Wins int32
}

type Session struct {
	Token  string
	Player *Player
}

func NewPlayer(id, name string) (*Player, error) {
	name = strings.TrimSpace(name)
	if name == "" || strings.ContainsRune(name, 0) || utf8.RuneCountInString(name) > 32 {
		return nil, ErrName
	}
	return &Player{ID: id, Name: name}, nil
}
