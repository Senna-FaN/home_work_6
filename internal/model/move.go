package model

import (
    "fmt"
    "time"
)

type Move struct {
    number    int
    player    *Player
    fromRow   int
    fromCol   int
    toRow     int
    toCol     int
    figure    string
    timestamp time.Time
}

func NewMove(number int, player *Player, fromRow, fromCol, toRow, toCol int, figure string) *Move {
    return &Move{
        number:    number,
        player:    player,
        fromRow:   fromRow,
        fromCol:   fromCol,
        toRow:     toRow,
        toCol:     toCol,
        figure:    figure,
        timestamp: time.Now(),
    }
}

func (m *Move) GetNumber() int           { return m.number }
func (m *Move) GetPlayer() *Player       { return m.player }
func (m *Move) GetFrom() (int, int)      { return m.fromRow, m.fromCol }
func (m *Move) GetTo() (int, int)        { return m.toRow, m.toCol }
func (m *Move) GetFigure() string        { return m.figure }
func (m *Move) GetTimestamp() time.Time  { return m.timestamp }

func (m *Move) GetDescription() string {
    letters := "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
    fromLetter := string(letters[m.fromCol])
    toLetter := string(letters[m.toCol])
    return fmt.Sprintf("Ход %d: %s - %s%d → %s%d [%s]",
        m.number, m.player.GetName(),
        fromLetter, m.fromRow+1,
        toLetter, m.toRow+1,
        m.figure,
    )
}

func (m *Move) SetTimestamp(t time.Time) { m.timestamp = t }
func (m *Move) EntityType() string       { return "move" }