package main

import (
	"snakeladder/internal/board"
	"snakeladder/internal/dice"
	"snakeladder/internal/entities"
	"snakeladder/internal/game"
)

func main() {
	boardBuilder := board.NewBuilder(100)

	board := boardBuilder.
		AddSnake(99, 10).
		AddSnake(70, 55).
		AddSnake(52, 42).
		AddLadder(2, 23).
		AddLadder(8, 34).
		AddLadder(40, 79).
		Build()

	players := []*entities.Player{
		entities.NewPlayer(1, "Madhav"),
		entities.NewPlayer(2, "John"),
	}

	diceObj := dice.NewNormalDice()

	gameInstance := game.NewGame(
		board,
		players,
		diceObj,
	)

	gameInstance.Start()

}
