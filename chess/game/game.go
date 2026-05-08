package game

import (
	"errors"

	"chess/board"
	"chess/pieces"
	"chess/player"
)

type Game struct {
	board         *board.Board
	players       []*player.Player
	validator     *MoveValidator
	turnManager   *TurnManager
	currentStatus GameStatus
}

func NewGame(
	player1 string,
	player2 string,
) *Game {

	return &Game{
		board:         board.NewBoard(),
		validator:     NewMoveValidator(),
		turnManager:   NewTurnManager(),
		currentStatus: IN_PROGRESS,
		players: []*player.Player{
			player.NewPlayer(player1, pieces.WHITE),
			player.NewPlayer(player2, pieces.BLACK),
		},
	}
}

func (g *Game) MakeMove(move Move) error {

	piece := g.board.GetPiece(move.From)

	if piece == nil {
		return errors.New("no piece found")
	}

	if piece.GetColor() != g.turnManager.CurrentTurn() {
		return errors.New("not your turn")
	}

	if !g.validator.Validate(g.board, move) {
		return errors.New("invalid move")
	}

	g.board.SetPiece(move.To, piece)
	g.board.SetPiece(move.From, nil)

	piece.SetPosition(move.To)

	g.turnManager.SwitchTurn()

	return nil
}
