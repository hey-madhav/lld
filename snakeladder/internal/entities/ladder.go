package entities

type Ladder struct {
	Start int
	End int
}

func NewLadder(start, end int) *Ladder {
	return &Ladder {
		Start: start,
		End: end,
	}
}

func (l *Ladder) GetStart() int {
	return l.Start
}

func (l *Ladder) GetEnd() int {
	return l.End
}