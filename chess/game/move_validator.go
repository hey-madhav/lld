package game

import "chess/board"

type MoveValidator struct{}

func NewMoveValidator() *MoveValidator {
	return &MoveValidator{}
}

func (m *MoveValidator) Validate(
	b *board.Board,
	move Move,
) bool {
	piece := b.GetPiece(move.From)

	if piece == nil {
		return false
	}

	return piece.CanMove(
		b.Grid,
		move.From,
		move.To,
	)
}
