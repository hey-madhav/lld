package strategy

import (
	"chess/board"
	"chess/pieces"
)

type MovementStrategy interface {
	ValidateMove(
		boardState [][]pieces.Piece,
		from board.Position,
		to board.Position,
	) bool
}
