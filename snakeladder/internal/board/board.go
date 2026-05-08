package board

type Board struct {
	Size  int
	Cells []*Cell
}

func NewBoard(size int) *Board {
	cells := make([]*Cell, size+1)

	for i := 0; i <= size; i++ {
		cells[i] = NewCell(i)
	}

	return &Board{
		Size:  size,
		Cells: cells,
	}
}

func (b *Board) AddJump(
	start int,
	end int,
	jump interface {
		GetStart() int
		GetEnd() int
	},
) {
	b.Cells[start].Jump = jump
}
