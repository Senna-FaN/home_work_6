package repository

import (
    "home_work_6/internal/model"
    "sync"
)

var (
    mu      sync.RWMutex
    Players []*model.Player
    Games   []*model.Game
    Moves   []*model.Move
    Boards  []*model.Board

    lastPlayerCount int
    lastGameCount   int
    lastMoveCount   int
    lastBoardCount  int
)

func Save(e model.Entity) {
    mu.Lock()
    defer mu.Unlock()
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

func GetNewItems() ([]*model.Player, []*model.Game, []*model.Move, []*model.Board) {
    mu.RLock()
    defer mu.RUnlock()
    var newPlayers []*model.Player
    var newGames []*model.Game
    var newMoves []*model.Move
    var newBoards []*model.Board

    if len(Players) > lastPlayerCount {
        newPlayers = Players[lastPlayerCount:]
        lastPlayerCount = len(Players)
    }
    if len(Games) > lastGameCount {
        newGames = Games[lastGameCount:]
        lastGameCount = len(Games)
    }
    if len(Moves) > lastMoveCount {
        newMoves = Moves[lastMoveCount:]
        lastMoveCount = len(Moves)
    }
    if len(Boards) > lastBoardCount {
        newBoards = Boards[lastBoardCount:]
        lastBoardCount = len(Boards)
    }
    return newPlayers, newGames, newMoves, newBoards
}