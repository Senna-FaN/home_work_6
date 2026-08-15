package logger

import (
    "context"
    "fmt"
    "home_work_6/internal/repository"
    "sync"
    "time"
)

func StartLogger(ctx context.Context, wg *sync.WaitGroup) {
    wg.Add(1)
    go func() {
        defer wg.Done()
        ticker := time.NewTicker(200 * time.Millisecond)
        defer ticker.Stop()
        for {
            select {
            case <-ctx.Done():
                return
            case <-ticker.C:
                newPlayers, newGames, newMoves, newBoards := repository.GetNewItems()
                if len(newPlayers) > 0 {
                    fmt.Printf("[LOG] Новые игроки: %d\n", len(newPlayers))
                }
                if len(newGames) > 0 {
                    fmt.Printf("[LOG] Новые игры: %d\n", len(newGames))
                }
                if len(newMoves) > 0 {
                    fmt.Printf("[LOG] Новые ходы: %d\n", len(newMoves))
                }
                if len(newBoards) > 0 {
                    fmt.Printf("[LOG] Новые доски: %d\n", len(newBoards))
                }
            }
        }
    }()
}