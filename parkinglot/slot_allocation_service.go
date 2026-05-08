package parkinglot

type SlotAllocationStrategy interface {
	FindSpot(spots []*ParkingSpot, vType VehicleType) *ParkingSpot
}

type NearestStrategy struct{}

func (s *NearestStrategy) FindSpot(spots []*ParkingSpot, vType VehicleType) *ParkingSpot {
	for _, spot := range spots {
		if spot.IsFree && isCompatible(spot.Type, vType) {
			return spot
		}
	}

	return nil
}

func isCompatible(spot SpotType, vType VehicleType) bool {
	switch vType {
	case Bike:
		return true
	case Car:
		return spot == Medium || spot == Large
	case Truck:
		return spot == Large
	}

	return false
}