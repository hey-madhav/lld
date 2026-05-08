package parkinglot

import "time"

type PricingStrategy interface {
	Calculate(entry time.Time, exit time.Time) int
}

type HourlyPricing struct {
	Rate int
}

func (p *HourlyPricing) Calculate(entry, exit time.Time) int {
	hours := int(exit.Sub(entry).Hours())

	if hours == 0 {
		hours = 1
	}

	return hours * p.Rate
}
