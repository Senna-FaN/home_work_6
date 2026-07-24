package repository

import "home_work_6/internal/model"

var (
	Players []*model.Player
	Games   []*model.Game
	Moves   []*model.Move
	Boards  []*model.Board
)

func Save(e model.Entity) {
	switch v := e.(type) {
	case *model.Player:
		Players = append(Players, v)
	case *model.Game:
		Games = append(Games, v)
	case *model.Move:
		Moves = append(Moves, v)
	case *model.Board:
		Boards = append(Boards, v)
	}
}
