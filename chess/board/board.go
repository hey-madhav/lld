package board

import "chess/pieces"

type Board struct {
	Grid [][]pieces.Piece
}

func NewBoard() *Board {
	grid := make([][]pieces.Piece, 8)

	for i := range grid {
		grid[i] = make([]pieces.Piece, 8)
	}

	return &Board{
		Grid: grid,
	}
}

func (b *Board) GetPiece(
	pos Position,
) pieces.Piece {
	return b.Grid[pos.Row][pos.Col]
}

func (b *Board) SetPiece(
	pos Position,
	piece pieces.Piece,
) {
	b.Grid[pos.Row][pos.Col] = piece
}