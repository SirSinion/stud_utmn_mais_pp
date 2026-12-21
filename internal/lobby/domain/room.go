package domain

import (
	"errors"
	"slices"
)

var (
	ErrClosed  = errors.New("room closed or full")
	ErrStarted = errors.New("game already started")
	ErrMember  = errors.New("players only")
	ErrHost    = errors.New("host only")
	ErrTooFew  = errors.New("need two players")
)

type Room struct {
	ID      string   `json:"id"`
	Players []string `json:"players"`
	Started bool     `json:"started"`
}

func (r *Room) Join(player string) error {
	if slices.Contains(r.Players, player) {
		return nil
	}
	if r.Started || len(r.Players) >= 4 {
		return ErrClosed
	}
	r.Players = append(r.Players, player)
	return nil
}

// The first remaining player becomes host.
func (r *Room) Leave(player string) error {
	if r.Started {
		return ErrStarted
	}
	i := slices.Index(r.Players, player)
	if i < 0 {
		return ErrMember
	}
	r.Players = slices.Delete(r.Players, i, i+1)
	return nil
}

func (r *Room) Start(player string) error {
	if len(r.Players) == 0 || r.Players[0] != player {
		return ErrHost
	}
	if len(r.Players) < 2 {
		return ErrTooFew
	}
	r.Started = true
	return nil
}
