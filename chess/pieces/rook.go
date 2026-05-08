package pieces

import (
	"chess/board"
	"chess/strategy"
)

type Rook struct {
	color    Color
	position board.Position
	strategy strategy.MovementStrategy
}

func NewRook(color Color, pos board.Position) *Rook {
	return &Rook{
		color:    color,
		position: pos,
		strategy: &strategy.StraightStrategy{},
	}
}

func (r *Rook) GetColor() Color {
	return r.color
}

func (r *Rook) GetPosition() board.Position {
	return r.position
}

func (r *Rook) SetPosition(pos board.Position) {
	r.position = pos
}

func (r *Rook) CanMove(
	boardState [][]Piece,
	from board.Position,
	to board.Position,
) bool {
	return r.strategy.ValidateMove(boardState, from, to)
}

func (r *Rook) GetSymbol() string {
	return "R"
}