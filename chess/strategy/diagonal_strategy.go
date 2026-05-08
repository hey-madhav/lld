package strategy

import (
	"chess/board"
	"chess/pieces"
	"math"
)

type DiagonalStrategy struct{}

func (d *DiagonalStrategy) ValidateMove(
	boardState [][]pieces.Piece,
	from board.Position,
	to board.Position,
) bool {
	rowDiff := math.Abs(float64(from.Row - to.Row))
	colDiff := math.Abs(float64(from.Col - to.Col))

	return rowDiff == colDiff
}
