package service

import (
    "home_work_6/internal/model"
    "home_work_6/internal/repository"
    "math/rand"
    "time"
)

func GenerateAndStore() {
    // В новых версиях Go можно заменить на локальный генератор,
    // но для совместимости оставлен вызов Seed
    rand.Seed(time.Now().UnixNano())
    switch rand.Intn(3) {
    case 0:
        p := model.NewPlayer("Random", "белые")
        repository.Save(p)
    case 1:
        g := model.NewGame(8, "Случайный1", "Случайный2")
        repository.Save(g)
    case 2:
        m := model.NewMove(99, nil, 0, 0, 0, 0, "?")
        repository.Save(m)
    }
}