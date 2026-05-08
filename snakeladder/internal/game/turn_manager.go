package game

import "snakeladder/internal/entities"

type TurnManager struct {
	players []*entities.Player
	index   int
}

func NewTurnManager(
	players []*entities.Player,
) *TurnManager {
	return &TurnManager{
		players: players,
		index:   0,
	}
}

func (t *TurnManager) CurrentPlayer() *entities.Player {
	return t.players[t.index]
}

func (t *TurnManager) NextTurn() {
	t.index = (t.index + 1) % len(t.players)
}