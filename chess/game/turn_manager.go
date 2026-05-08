package game

import "chess/pieces"

type TurnManager struct {
	current pieces.Color
}

func NewTurnManager() *TurnManager {
	return &TurnManager{
		current: pieces.WHITE,
	}
}

func (t *TurnManager) CurrentTurn() pieces.Color {
	return t.current
}

func (t *TurnManager) SwitchTurn() {
	if t.current == pieces.WHITE {
		t.current = pieces.BLACK
	} else {
		t.current = pieces.WHITE
	}
}