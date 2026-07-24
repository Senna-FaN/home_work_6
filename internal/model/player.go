package model

import "fmt"

type Player struct {
    name  string
    color string
}

func NewPlayer(name, color string) *Player {
    return &Player{name: name, color: color}
}

func (p *Player) GetName() string  { return p.name }
func (p *Player) GetColor() string { return p.color }

func (p *Player) SetName(name string) {
    if name != "" {
        p.name = name
    }
}

func (p *Player) SetColor(color string) {
    if color == "белые" || color == "чёрные" {
        p.color = color
    }
}

func (p *Player) GetInfo() string {
    return fmt.Sprintf("%s (%s)", p.name, p.color)
}

func (p *Player) EntityType() string { return "player" }