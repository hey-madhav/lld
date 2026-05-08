package board

import "snakeladder/internal/entities"

type Builder struct {
	board *Board
}

func NewBuilder(size int) *Builder {
	return &Builder{
		board: NewBoard(size),
	}
}

func (b *Builder) AddSnake(
	start, end int,
) *Builder {
	snake := entities.NewSnake(start, end)
	b.board.AddJump(start, end, snake)

	return b
}

func (b *Builder) AddLadder(
	start, end int,
) *Builder {
	ladder := entities.NewLadder(start, end)
	b.board.AddJump(start, end, ladder)

	return b
}

func (b *Builder) Build() *Board {
	return b.board
}
