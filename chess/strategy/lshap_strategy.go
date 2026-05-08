package strategy

import (
	"chess/board"
	"chess/pieces"
	"math"
)

type LShapeStrategy struct{}

func (l *LShapeStrategy) ValidateMove(
	boardState [][]pieces.Piece,
	from board.Position,
	to board.Position,
) bool {
	rowDiff := math.Abs(float64(from.Row - to.Row))
	colDiff := math.Abs(float64(from.Col - to.Col))

	return (rowDiff == 2 && colDiff == 1) || (rowDiff == 1 && colDiff == 2)
}
