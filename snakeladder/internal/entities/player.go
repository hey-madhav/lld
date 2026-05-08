package entities

type Player struct {
	ID       int
	Name     string
	Position int
}

func NewPlayer(id int, name string) *Player {
	return &Player{
		ID: id,
		Name: name,
		Position: 0,
	}
}
