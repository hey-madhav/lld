package entities

type Snake struct {
	Start int
	End   int
}

func NewSnake(
	start int,
	end int,
) *Snake {
	return &Snake{
		Start: start,
		End: end,
	}
}

func (s *Snake) GetStart() int {
	return s.Start
}

func (s *Snake) GetEnd() int {
	return s.End
}