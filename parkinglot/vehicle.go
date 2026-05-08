package parkinglot

type VehicleType string

const (
	Car   VehicleType = "car"
	Bike  VehicleType = "bike"
	Truck VehicleType = "truck"
)

type Vehicle struct {
	Number string
	Type   VehicleType
}

func NewVehicle(number string, vType VehicleType) *Vehicle {
	return &Vehicle{
		Number: number,
		Type: vType,
	}
}