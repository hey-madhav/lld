package elevator

type Direction int

const (
	Up Direction = iota
	Down
	Idle
)

type ElevatorState int

const (
	Moving ElevatorState = iota
	Stopped
	DoorOpen
)

type ExternalRequest struct {
	Floor     int
	Direction Direction
}

type InternalRequest struct {
	Floor int
}
