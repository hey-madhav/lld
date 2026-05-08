package game

import (
	"snakeladder/internal/board"
	"snakeladder/internal/contracts"
	"snakeladder/internal/entities"
)

type Game struct {
	board         *board.Board
	players       []*entities.Player
	dice          contracts.Dice
	turnManager   *TurnManager
	moveService   *MoveService
	winnerService *WinnerService
	status        GameStatus
}

func NewGame(
	board *board.Board,
	players []*entities.Player,
	dice contracts.Dice,
) *Game {
	return &Game{
		board:         board,
		players:       players,
		dice:          dice,
		turnManager:   NewTurnManager(players),
		moveService:   NewMoveService(),
		winnerService: NewWinnerService(),
		status:        IN_PROGRESS,
	}
}

func (g *Game) Start() {
	for g.status == IN_PROGRESS {
		player := g.turnManager.CurrentPlayer()

		diceValue := g.dice.Roll()

		g.moveService.MovePlayer(
			player, diceValue, g.board,
		)

		if g.winnerService.HasWon(
			player,
			g.board.Size,
		) {
			g.status = FINISHED

			return
		}

		g.turnManager.NextTurn()
	}
}
