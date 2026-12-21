package game

import (
	"cosmic/api"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	maxEnergy      = 6
	chargeAmount   = 3
	winningSignals = 4
)

func applyAction(s *api.State, ship *api.Ship, action string) error {
	switch action {
	case "charge":
		ship.Energy = min(maxEnergy, ship.Energy+chargeAmount)
	case "scan":
		if ship.Energy < s.Price {
			return status.Error(codes.FailedPrecondition, "not enough energy")
		}
		ship.Energy -= s.Price
		ship.Signals++
		if ship.Signals == winningSignals {
			s.Winner = ship.Player
		}
	default:
		return status.Error(codes.InvalidArgument, "use scan or charge")
	}
	return nil
}
