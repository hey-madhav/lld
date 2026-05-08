package parkinglot

type SpotType string

const (
	Small  SpotType = "small"
	Medium SpotType = "medium"
	Large  SpotType = "large"
)

type ParkingSpot struct {
	ID      int
	Type    SpotType
	IsFree  bool
	Vehicle *Vehicle
}
