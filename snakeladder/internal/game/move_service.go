package game

import (
	"snakeladder/internal/board"
	"snakeladder/internal/entities"
)

type MoveService struct{}

func NewMoveService() *MoveService {
	return &MoveService{}
}

func (m *MoveService) MovePlayer(
	player *entities.Player,
	diceValue int,
	board *board.Board,
) {
	nextPosition := player.Position + diceValue

	if nextPosition > board.Size {
		return
	}

	cell := board.Cells[nextPosition]

	if cell.Jump != nil {
		nextPosition = cell.Jump.GetEnd()
	}

	player.Position = nextPosition
}
