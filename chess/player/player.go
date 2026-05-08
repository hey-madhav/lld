package player

import "chess/pieces"

type Player struct {
	Name  string
	Color pieces.Color
}

func NewPlayer(name string, color pieces.Color) *Player {
	return &Player{
		Name: name,
		Color: color,
	}
}
