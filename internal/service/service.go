package service

import (
    "context"
    "home_work_6/internal/model"
    "home_work_6/internal/repository"
    "math/rand"
    "sync"
    "time"
)

func StartProducer(ctx context.Context, wg *sync.WaitGroup, ch chan<- model.Entity) {
    wg.Add(1)
    go func() {
        defer wg.Done()
        ticker := time.NewTicker(1 * time.Second)
        defer ticker.Stop()
        for {
            select {
            case <-ctx.Done():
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

func StartConsumer(ctx context.Context, wg *sync.WaitGroup, ch <-chan model.Entity) {
    wg.Add(1)
    go func() {
        defer wg.Done()
        for {
            select {
            case <-ctx.Done():
                return
            case e := <-ch:
                repository.Save(e)
            }
        }
    }()
}