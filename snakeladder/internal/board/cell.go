package board

import "snakeladder/internal/contracts"

type Cell struct {
	Number int
	Jump   contracts.Jump
}

func NewCell(number int) *Cell {
	return &Cell{
		Number: number,
	}
}
