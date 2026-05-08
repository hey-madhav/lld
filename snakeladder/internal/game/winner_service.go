package game

import "snakeladder/internal/entities"

type WinnerService struct{}

func NewWinnerService() *WinnerService {
	return &WinnerService{}
}

func (w *WinnerService) HasWon(
	player *entities.Player,
	boardSize int,
) bool {
	return player.Position == boardSize
}
