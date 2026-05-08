package elevator

import "time"

type ElevatorService struct {
	elevators []*Elevator
	strategy  SchedulingStrategy

	requestCh chan ExternalRequest
}

func (s *ElevatorService) Start() {
	go s.listenRequests()

	for {
		for _, e := range s.elevators {
			go e.Step()
		}
		time.Sleep(500 * time.Millisecond)
	}
}

func (s *ElevatorService) listenRequests() {
	for req := range s.requestCh {
		e := s.strategy.SelectElevator(req, s.elevators)
		e.AddRequest(req.Floor)
	}
}

func (s *ElevatorService) RequestElevator(floor int, dir Direction) {
	s.requestCh <- ExternalRequest{
		Floor:     floor,
		Direction: dir,
	}
}

func NewElevator(id int) *Elevator {
	return &Elevator{
		ID:        id,
		Direction: Idle,
		upStops:   make(map[int]bool),
		downStops: make(map[int]bool),
	}
}

func NewService(n int) *ElevatorService {
	elevators := make([]*Elevator, n)

	for i := 0; i < n; i++ {
		elevators[i] = NewElevator(i)
	}

	return &ElevatorService{
		elevators: elevators,
		strategy: &SmartStrategy{},
		requestCh: make(chan ExternalRequest, 100),
	}
}
