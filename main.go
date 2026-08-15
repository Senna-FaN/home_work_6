package main

import (
    "bufio"
    "context"
    "fmt"
    "math/rand"
    "os"
    "os/signal"
    "strconv"
    "strings"
    "sync"
    "syscall"
    "time"

    "home_work_6/internal/logger"
    "home_work_6/internal/model"
    "home_work_6/internal/service"
)

var mu sync.Mutex

func main() {
    ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
    defer stop()

    rand.Seed(time.Now().UnixNano())
    reader := bufio.NewReader(os.Stdin)

    fmt.Print("Введите количество досок (1 или больше): ")
    input, _ := reader.ReadString('\n')
    input = strings.TrimSpace(input)
    numBoards, err := strconv.Atoi(input)
    if err != nil || numBoards < 1 {
        numBoards = 1
    }

    var wg sync.WaitGroup
    entityChan := make(chan model.Entity, 10)
    service.StartProducer(ctx, &wg, entityChan)
    service.StartConsumer(ctx, &wg, entityChan)
    logger.StartLogger(ctx, &wg)

    if numBoards == 1 {
        runSingleBoard(ctx, reader)
    } else {
        runMultiBoard(ctx, numBoards, &wg)
    }

    wg.Wait()
    fmt.Println("Программа завершена.")
}

func runSingleBoard(ctx context.Context, reader *bufio.Reader) {
    fmt.Print("Введите размер доски: ")
    input, _ := reader.ReadString('\n')
    size, _ := strconv.Atoi(strings.TrimSpace(input))
    if size <= 0 {
        size = 8
    }

    fmt.Print("Имя первого игрока (белые): ")
    p1, _ := reader.ReadString('\n')
    p1 = strings.TrimSpace(p1)
    if p1 == "" {
        p1 = "Игрок1"
    }
    fmt.Print("Имя второго игрока (чёрные): ")
    p2, _ := reader.ReadString('\n')
    p2 = strings.TrimSpace(p2)
    if p2 == "" {
        p2 = "Игрок2"
    }

    game := model.NewGame(size, p1, p2)

    cmdChan := make(chan string)
    go func() {
        for {
            cmd, err := reader.ReadString('\n')
            if err != nil {
                return
            }
            cmdChan <- strings.TrimSpace(cmd)
        }
    }()

    for !game.IsOver() {
        select {
        case <-ctx.Done():
            fmt.Println("\nВыход по сигналу ОС...")
            return
        case cmd := <-cmdChan:
            processCommand(cmd, game)
        default:
            fmt.Print("\033[2J\033[H")
            fmt.Print(game.GetBoard().Render(game.GetPlayer1(), game.GetPlayer2()))
            fmt.Printf("\nХодят: %s | Время игры: %s | Последний ход: %s назад\n",
                game.GetCurrentPlayer().GetInfo(),
                game.GetDuration().Round(time.Second),
                time.Since(game.GetLastMoveTime()).Round(time.Millisecond))
            fmt.Print("Введите ход (например, E2 E4), 'сдался' или 'автоход N': ")
            time.Sleep(100 * time.Millisecond)
        }
    }

    fmt.Print("\033[2J\033[H")
    fmt.Print(game.GetBoard().Render(game.GetPlayer1(), game.GetPlayer2()))
    fmt.Println(game.GetGameInfo())
    if game.GetWinner() != nil {
        fmt.Printf("Победитель: %s\n", game.GetWinner().GetInfo())
    }
}

func processCommand(cmd string, game *model.Game) {
    cmdLower := strings.ToLower(cmd)
    switch {
    case cmdLower == "сдался":
        game.EndGame(game.GetOpponent())
    case strings.HasPrefix(cmdLower, "автоход"):
        parts := strings.Fields(cmd)
        if len(parts) == 2 {
            if n, err := strconv.Atoi(parts[1]); err == nil {
                autoMove(game, n)
            }
        }
    default:
        fromRow, fromCol, toRow, toCol, err := parseMove(cmd, game.GetBoard().GetSize())
        if err != nil {
            fmt.Println("Ошибка:", err)
            time.Sleep(1 * time.Second)
            return
        }
        cur := game.GetCurrentPlayer()
        if !isOwnFigure(game.GetBoard(), fromRow, fromCol, cur.GetColor()) {
            fmt.Println("Это не ваша фигура!")
            time.Sleep(1 * time.Second)
            return
        }
        game.AddMove(cur, fromRow, fromCol, toRow, toCol)
    }
}

func runMultiBoard(ctx context.Context, numBoards int, wg *sync.WaitGroup) {
    fmt.Printf("Запущена симуляция на %d досках. Нажмите Ctrl+C для выхода.\n", numBoards)
    for i := 0; i < numBoards; i++ {
        wg.Add(1)
        go func(id int) {
            defer wg.Done()
            game := model.NewGame(8, fmt.Sprintf("Белые%d", id), fmt.Sprintf("Чёрные%d", id))
            ticker := time.NewTicker(1 * time.Second)
            defer ticker.Stop()
            for {
                select {
                case <-ctx.Done():
                    return
                case <-ticker.C:
                    doRandomMove(game)
                    mu.Lock()
                    fmt.Printf("\n=== Доска %d ===\n", id)
                    fmt.Print(game.GetBoard().Render(game.GetPlayer1(), game.GetPlayer2()))
                    fmt.Printf("Ходят: %s | Время игры: %s | Последний ход: %s назад\n",
                        game.GetCurrentPlayer().GetInfo(),
                        game.GetDuration().Round(time.Second),
                        time.Since(game.GetLastMoveTime()).Round(time.Millisecond))
                    mu.Unlock()
                }
            }
        }(i)
    }
}

func doRandomMove(game *model.Game) {
    cur := game.GetCurrentPlayer()
    figures := game.GetBoard().FindFigures(cur.GetColor())
    if len(figures) == 0 {
        game.EndGame(game.GetOpponent())
        return
    }
    from := figures[rand.Intn(len(figures))]
    toRow := rand.Intn(game.GetBoard().GetSize())
    toCol := rand.Intn(game.GetBoard().GetSize())
    game.AddMove(cur, from[0], from[1], toRow, toCol)
}

func autoMove(game *model.Game, n int) {
    for i := 0; i < n && !game.IsOver(); i++ {
        doRandomMove(game)
        fmt.Print("\033[2J\033[H")
        fmt.Print(game.GetBoard().Render(game.GetPlayer1(), game.GetPlayer2()))
        fmt.Printf("Автоход %d/%d\n", i+1, n)
        time.Sleep(1 * time.Second)
    }
}

func isOwnFigure(board *model.Board, row, col int, color string) bool {
    fig := board.GetCell(row, col)
    if fig == " " {
        return false
    }
    for _, f := range board.FindFigures(color) {
        if f[0] == row && f[1] == col {
            return true
        }
    }
    return false
}

func parseMove(input string, size int) (int, int, int, int, error) {
    parts := strings.Fields(input)
    if len(parts) != 2 {
        return 0, 0, 0, 0, fmt.Errorf("нужно два поля: A2 A3")
    }
    fromRow, fromCol, err := parseCell(parts[0], size)
    if err != nil {
        return 0, 0, 0, 0, err
    }
    toRow, toCol, err := parseCell(parts[1], size)
    return fromRow, fromCol, toRow, toCol, err
}

func parseCell(s string, size int) (int, int, error) {
    if len(s) < 2 {
        return 0, 0, fmt.Errorf("неверный формат: %s", s)
    }
    col := int(strings.ToUpper(s[:1])[0] - 'A')
    if col < 0 || col >= size {
        return 0, 0, fmt.Errorf("буква вне диапазона")
    }
    row, err := strconv.Atoi(s[1:])
    if err != nil {
        return 0, 0, err
    }
    row = size - row
    if row < 0 || row >= size {
        return 0, 0, fmt.Errorf("цифра вне диапазона")
    }
    return row, col, nil
}