package elevator

import "math"

type SchedulingStrategy interface {
	SelectElevator(req ExternalRequest, elevators []*Elevator) *Elevator
}

type SmartStrategy struct{}

func (s *SmartStrategy) SelectElevator(req ExternalRequest, elevators []*Elevator) *Elevator {
	var best *Elevator
	bestScore := math.MaxInt

	for _, e := range elevators {
		score := 0

		if e.Direction == Idle {
			score -= 50
		}

		if canServe(e, req) {
			score -= 20
		} else {
			score += 50
		}

		score += abs(e.CurrentFloor - req.Floor)

		if score < bestScore {
			bestScore = score
			best = e
		}
	}

	return best
}

func canServe(e *Elevator, req ExternalRequest) bool {
	if e.Direction == Idle {
		return true
	}

	if e.Direction == Up && req.Floor >= e.CurrentFloor && req.Direction == Up {
		return true
	}

	if e.Direction == Down && req.Floor <= e.CurrentFloor && req.Direction == Down {
		return true
	}

	return false
}

func abs(n int) int {
	if n >= 0 {
		return n
	}

	return -n
}