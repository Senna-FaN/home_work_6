package model

import (
    "fmt"
    "strings"
)

type Board struct {
    size      int
    cells     [][]string
    whiteFigs []string
    blackFigs []string
}

func NewBoard(size int) *Board {
    b := &Board{
        size:      size,
        whiteFigs: []string{"♖", "♘", "♗", "♕", "♔", "♗", "♘", "♖"},
        blackFigs: []string{"♜", "♞", "♝", "♛", "♚", "♝", "♞", "♜"},
    }
    b.cells = make([][]string, size)
    for i := 0; i < size; i++ {
        b.cells[i] = make([]string, size)
        for j := 0; j < size; j++ {
            b.cells[i][j] = " "
        }
    }
    b.initFigures()
    return b
}

func (b *Board) initFigures() {
    for j := 0; j < b.size; j++ {
        b.cells[0][j] = b.blackFigs[j%len(b.blackFigs)]
        b.cells[1][j] = "♟"
        b.cells[b.size-2][j] = "♙"
        b.cells[b.size-1][j] = b.whiteFigs[j%len(b.whiteFigs)]
    }
}

func (b *Board) GetSize() int { return b.size }

func (b *Board) GetCell(row, col int) string {
    if row >= 0 && row < b.size && col >= 0 && col < b.size {
        return b.cells[row][col]
    }
    return " "
}

func (b *Board) SetCell(row, col int, figure string) {
    if row >= 0 && row < b.size && col >= 0 && col < b.size {
        b.cells[row][col] = figure
    }
}

func (b *Board) IsWhiteCell(row, col int) bool {
    return (row+col)%2 == 0
}

func (b *Board) Render(p1, p2 *Player) string {
    var sb strings.Builder
    letters := "ABCDEFGHIJKLMNOPQRSTUVWXYZ"

    sb.WriteString("   ")
    for j := 0; j < b.size; j++ {
        if j < len(letters) {
            sb.WriteByte(' ')
            sb.WriteByte(letters[j])
            sb.WriteByte(' ')
        }
    }
    sb.WriteByte('\n')

    for i := 0; i < b.size; i++ {
        fmt.Fprintf(&sb, "%2d ", b.size-i)

        for j := 0; j < b.size; j++ {
            if b.IsWhiteCell(i, j) {
                sb.WriteString("\033[48;5;255m")
            } else {
                sb.WriteString("\033[48;5;240m")
            }
            sb.WriteByte(' ')
            sb.WriteString(b.cells[i][j])
            sb.WriteByte(' ')
            sb.WriteString("\033[0m")
        }
        fmt.Fprintf(&sb, "%2d", b.size-i)

        switch i {
        case b.size/2 - 1:
            sb.WriteString("  ")
            sb.WriteString(p1.GetInfo())
        case b.size/2:
            sb.WriteString("  ")
            sb.WriteString(p2.GetInfo())
        }
        sb.WriteByte('\n')
    }

    sb.WriteString("   ")
    for j := 0; j < b.size; j++ {
        if j < len(letters) {
            sb.WriteByte(' ')
            sb.WriteByte(letters[j])
            sb.WriteByte(' ')
        }
    }
    sb.WriteByte('\n')
    return sb.String()
}

func (b *Board) FindFigures(color string) [][2]int {
    white := map[string]bool{"♙": true, "♖": true, "♘": true, "♗": true, "♕": true, "♔": true}
    black := map[string]bool{"♟": true, "♜": true, "♞": true, "♝": true, "♛": true, "♚": true}
    var res [][2]int
    for i := 0; i < b.size; i++ {
        for j := 0; j < b.size; j++ {
            f := b.cells[i][j]
            if (color == "белые" && white[f]) || (color == "чёрные" && black[f]) {
                res = append(res, [2]int{i, j})
            }
        }
    }
    return res
}

func (b *Board) GetBoardState() string {
    var state strings.Builder
    for i := 0; i < b.size; i++ {
        for j := 0; j < b.size; j++ {
            if b.cells[i][j] == " " {
                state.WriteString(".")
            } else {
                state.WriteString(b.cells[i][j])
            }
        }
        state.WriteString("\n")
    }
    return state.String()
}

func (b *Board) EntityType() string { return "board" }