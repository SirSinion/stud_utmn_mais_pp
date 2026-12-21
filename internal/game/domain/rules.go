package domain

const (
	maxEnergy      = 6
	chargeAmount   = 3
	winningSignals = 4
)

func applyAction(s *State, ship *Ship, action string) error {
	switch action {
	case "charge":
		ship.Energy = min(maxEnergy, ship.Energy+chargeAmount)
	case "scan":
		if ship.Energy < s.Price {
			return ErrEnergy
		}
		ship.Energy -= s.Price
		ship.Signals++
		if ship.Signals == winningSignals {
			s.Winner = ship.Player
		}
	default:
		return ErrAction
	}
	return nil
}
