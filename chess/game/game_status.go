package game

type GameStatus string

const (
	IN_PROGRESS GameStatus = "IN_PROGRESS"
	CHECK       GameStatus = "CHECK"
	CHECKMATE   GameStatus = "CHECKMATE"
	STALEMATE   GameStatus = "STALEMATE"
)
