package elevator

import (
	"fmt"
	"sort"
	"sync"
	"time"
)

type Elevator struct {
	ID           int
	CurrentFloor int
	Direction    Direction
	State        ElevatorState

	upStops   map[int]bool
	downStops map[int]bool

	upQueue   []int
	downQueue []int

	MaxCapacity int
	Load        int

	mu sync.Mutex
}

func (e *Elevator) AddRequest(floor int) {
	e.mu.Lock()
	defer e.mu.Unlock()

	if floor == e.CurrentFloor {
		e.openDoor()
		return
	}

	if floor > e.CurrentFloor {
		if !e.upStops[floor] {
			e.upStops[floor] = true
			e.upQueue = append(e.upQueue, floor)
			sort.Ints(e.upQueue)
		}
	} else {
		if !e.downStops[floor] {
			e.downStops[floor] = true
			e.downQueue = append(e.downQueue, floor)
			sort.Slice(e.downQueue, func(i, j int) bool {
				return e.downQueue[i] > e.downQueue[j]
			})
		}
	}
}

func (e *Elevator) Step() {
	e.mu.Lock()
	defer e.mu.Unlock()

	switch e.Direction {
	case Up:
		e.moveUp()
	case Down:
		e.moveDown()
	case Idle:
		e.pickDirection()
	}
}

func (e *Elevator) moveUp() {
	if len(e.upQueue) == 0 {
		e.Direction = Down
		return
	}

	next := e.upQueue[0]

	if e.CurrentFloor == next {
		e.openDoor()
		delete(e.upStops, next)
		e.upQueue = e.upQueue[1:]
	} else {
		e.CurrentFloor++
		e.State = Moving
	}
}

func (e *Elevator) moveDown() {
	if len(e.downQueue) == 0 {
		e.Direction = Up
		return
	}

	next := e.downQueue[0]

	if e.CurrentFloor == next {
		e.openDoor()
		delete(e.downStops, next)
		e.downQueue = e.downQueue[1:]
	} else {
		e.CurrentFloor--
		e.State = Moving
	}
}

func (e *Elevator) pickDirection() {
	if len(e.upQueue) > 0 {
		e.Direction = Up
	} else if len(e.downQueue) > 0 {
		e.Direction = Down
	} else {
		e.Direction = Idle
	}
}

func (e *Elevator) openDoor() {
	e.State = DoorOpen
	fmt.Printf("Elevator %d opening at floor %d\n", e.ID, e.CurrentFloor)

	time.Sleep(300 * time.Millisecond)
	e.State = Stopped
}
