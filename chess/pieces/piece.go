package pieces

import "chess/board"

type Piece interface {
	GetColor() Color
	GetPosition() board.Position
	SetPosition(position board.Position)

	CanMove(
		boardState [][]Piece,
		from board.Position,
		to board.Position,
	)

	GetSymbol() string
}
