package parkinglot

import (
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
)

type ParkingLot struct {
	spots    map[string]*ParkingSpot
	tickets  map[string]*Ticket
	strategy SlotAllocationStrategy
	pricing  PricingStrategy
	mu       sync.Mutex
}

var instance *ParkingLot

func NewParkingLot(spots [])

func (p *ParkingLot) Park(v *Vehicle) (*Ticket, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	spot := p.strategy.FindSpot(p.spots, v.Type)
	if spot == nil {
		return nil, fmt.Errorf("No spots available")
	}

	spot.IsFree = false
	spot.Vehicle = v

	ticket := &Ticket{
		ID:        uuid.New().String(),
		Vehicle:   v,
		SpotID:    spot.ID,
		EntryTime: time.Now(),
	}

	p.tickets[ticket.ID] = ticket
	return ticket, nil
}

func (p *ParkingLot) Exit(ticketID string) (int, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	ticket, ok := p.tickets[ticketID]
	if !ok {
		return 0, fmt.Errorf("invalid ticket")
	}

	spot := p.spots[ticket.SpotID]
	spot.IsFree = true
	spot.Vehicle = nil

	fee := p.pricing.Calculate(ticket.EntryTime, time.Now())
	return fee, nil
}
