package service

import (
    "home_work_6/internal/model"
    "home_work_6/internal/repository"
    "math/rand"
    "time"
)

func StartProducer(ch chan<- model.Entity, stop <-chan struct{}) {
    go func() {
        ticker := time.NewTicker(1 * time.Second)
        defer ticker.Stop()
        for {
            select {
            case <-stop:
                return
            case <-ticker.C:
                switch rand.Intn(3) {
                case 0:
                    ch <- model.NewPlayer("Random", "белые")
                case 1:
                    ch <- model.NewGame(8, "Случайный1", "Случайный2")
                case 2:
                    ch <- model.NewMove(99, nil, 0, 0, 0, 0, "?")
                }
            }
        }
    }()
}

func StartConsumer(ch <-chan model.Entity, stop <-chan struct{}) {
    go func() {
        for {
            select {
            case <-stop:
                return
            case e := <-ch:
                repository.Save(e)
            }
        }
    }()
}