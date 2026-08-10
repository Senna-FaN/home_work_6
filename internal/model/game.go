package model

import (
    "fmt"
    "strings"
    "time"
)

type Game struct {
    board        *Board
    player1      *Player
    player2      *Player
    moves        []*Move
    startTime    time.Time
    lastMoveTime time.Time
    isOver       bool
    winner       *Player
}

func NewGame(size int, name1, name2 string) *Game {
    return &Game{
        board:        NewBoard(size),
        player1:      NewPlayer(name1, "белые"),
        player2:      NewPlayer(name2, "чёрные"),
        moves:        make([]*Move, 0),
        startTime:    time.Now(),
        lastMoveTime: time.Now(),
    }
}

func (g *Game) GetBoard() *Board           { return g.board }
func (g *Game) GetPlayer1() *Player        { return g.player1 }
func (g *Game) GetPlayer2() *Player        { return g.player2 }
func (g *Game) GetMoves() []*Move          { return g.moves }
func (g *Game) GetLastMoveTime() time.Time { return g.lastMoveTime }

func (g *Game) AddMove(player *Player, fromRow, fromCol, toRow, toCol int) bool {
    if g.isOver { return false }
    fig := g.board.GetCell(fromRow, fromCol)
    if fig == " " { return false }
    move := NewMove(len(g.moves)+1, player, fromRow, fromCol, toRow, toCol, fig)
    g.board.SetCell(toRow, toCol, fig)
    g.board.SetCell(fromRow, fromCol, " ")
    g.moves = append(g.moves, move)
    g.lastMoveTime = time.Now()
    return true
}

func (g *Game) EndGame(winner *Player) { g.isOver = true; g.winner = winner }
func (g *Game) IsOver() bool           { return g.isOver }
func (g *Game) GetWinner() *Player     { return g.winner }
func (g *Game) GetDuration() time.Duration { return time.Since(g.startTime) }

func (g *Game) GetCurrentPlayer() *Player {
    if len(g.moves)%2 == 0 { return g.player1 }
    return g.player2
}
func (g *Game) GetOpponent() *Player {
    if g.GetCurrentPlayer() == g.player1 { return g.player2 }
    return g.player1
}

func (g *Game) GetGameInfo() string {
    var sb strings.Builder
    sb.WriteString("🎮 Шахматная партия\n")
    sb.WriteString(fmt.Sprintf("Размер доски: %dx%d\n", g.board.GetSize(), g.board.GetSize()))
    sb.WriteString(fmt.Sprintf("Игрок 1: %s\n", g.player1.GetInfo()))
    sb.WriteString(fmt.Sprintf("Игрок 2: %s\n", g.player2.GetInfo()))
    sb.WriteString(fmt.Sprintf("Ходов: %d\n", len(g.moves)))
    sb.WriteString(fmt.Sprintf("Время игры: %s\n", g.GetDuration().Round(time.Second)))
    if g.isOver {
        sb.WriteString("✅ Игра завершена\n")
        if g.winner != nil { sb.WriteString(fmt.Sprintf("Победитель: %s\n", g.winner.GetInfo())) }
    } else {
        sb.WriteString("🔄 Игра продолжается\n")
    }
    return sb.String()
}

func (g *Game) GetMovesHistory() string {
    if len(g.moves) == 0 { return "Ходов пока не было\n" }
    var sb strings.Builder
    sb.WriteString("📝 История ходов:\n")
    for _, m := range g.moves {
        sb.WriteString(m.GetDescription())
        sb.WriteString("\n")
    }
    return sb.String()
}

func (g *Game) EntityType() string { return "game" }