package game

import (
	"cosmic/api"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"math/rand/v2"
)

func New(room *api.Room) *api.State {
	s := &api.State{Id: room.Id, Price: 2}
	for _, id := range room.Players {
		s.Ships = append(s.Ships, &api.Ship{Player: id, Energy: 2})
	}
	return s
}

func Move(s *api.State, player, action string) error {
	if s.Winner != "" {
		return status.Error(codes.FailedPrecondition, "game over")
	}
	ship := s.Ships[int(s.Turn)%len(s.Ships)]
	if ship.Player != player {
		return status.Error(codes.PermissionDenied, "not your turn")
	}
	switch action {
	case "charge":
		ship.Energy = min(6, ship.Energy+3)
	case "scan":
		if ship.Energy < s.Price {
			return status.Error(codes.FailedPrecondition, "not enough energy")
		}
		ship.Energy -= s.Price
		ship.Signals++
		if ship.Signals == 4 {
			s.Winner = player
		}
	default:
		return status.Error(codes.InvalidArgument, "use scan or charge")
	}
	s.Turn++
	s.Price = 1 + rand.Int32N(4)
	return nil
}
