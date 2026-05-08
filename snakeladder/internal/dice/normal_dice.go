package dice

import (
	"math/rand"
	"time"
)

type NormalDice struct {
	min int
	max int
}

func NewNormalDice() *NormalDice {
	rand.Seed(time.Now().UnixNano())

	return &NormalDice{
		min: 1,
		max: 6,
	}
}

func (d *NormalDice) Roll() int {
	return rand.Intn(d.max-d.min+1) + d.min
}
