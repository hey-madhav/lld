package parkinglot

import "time"

type Ticket struct {
	ID        string
	Vehicle   *Vehicle
	SpotID    int
	EntryTime time.Time
}
