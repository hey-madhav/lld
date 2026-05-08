package strategy

import (
	"chess/board"
	"chess/pieces"
)

type StraightStrategy struct{}

func (s *StraightStrategy) ValidateMove(
	boardState [][]pieces.Piece,
	from board.Position,
	to board.Position,
) bool {
	if from.Row != to.Row && from.Col != to.Col {
		return false
	}

	return true
}
