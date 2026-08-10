package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"home_work_6/internal/logger"
	"home_work_6/internal/model"
	"home_work_6/internal/service"
)

var (
	stopChan = make(chan struct{})
	mu       sync.Mutex
)

func main() {
	rand.Seed(time.Now().UnixNano())
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Введите количество досок (1 или больше): ")
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)
	numBoards, err := strconv.Atoi(input)
	if err != nil || numBoards < 1 {
		fmt.Println("Некорректное число, установлено 1")
		numBoards = 1
	}

	entityChan := make(chan model.Entity, 10)
	service.StartProducer(entityChan, stopChan)
	service.StartConsumer(entityChan, stopChan)
	logger.StartLogger(stopChan)

	if numBoards == 1 {
		runSingleBoard(reader)
	} else {
		runMultiBoard(numBoards)
	}

	close(stopChan)
	fmt.Println("Программа завершена.")
}

func runSingleBoard(reader *bufio.Reader) {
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
	for !game.IsOver() {
		fmt.Print("\033[2J\033[H")
		fmt.Print(game.GetBoard().Render(game.GetPlayer1(), game.GetPlayer2()))
		fmt.Printf("\nХодят: %s | Время игры: %s | Последний ход: %s назад\n",
			game.GetCurrentPlayer().GetInfo(),
			game.GetDuration().Round(time.Second),
			time.Since(game.GetLastMoveTime()).Round(time.Millisecond))
		fmt.Print("Введите ход (E2 E4), 'сдался' или 'автоход N': ")
		cmd, _ := reader.ReadString('\n')
		cmd = strings.TrimSpace(cmd)
		cmdLower := strings.ToLower(cmd)

		switch {
		case cmdLower == "сдался":
			game.EndGame(game.GetOpponent())
		case strings.HasPrefix(cmdLower, "автоход"):
			parts := strings.Fields(cmd)
			if len(parts) == 2 {
				n, _ := strconv.Atoi(parts[1])
				autoMove(game, n)
			}
		default:
			fromRow, fromCol, toRow, toCol, err := parseMove(cmd, game.GetBoard().GetSize())
			if err != nil {
				fmt.Println("Ошибка:", err)
				time.Sleep(1 * time.Second)
				continue
			}
			cur := game.GetCurrentPlayer()
			if !isOwnFigure(game.GetBoard(), fromRow, fromCol, cur.GetColor()) {
				fmt.Println("Это не ваша фигура!")
				time.Sleep(1 * time.Second)
				continue
			}
			game.AddMove(cur, fromRow, fromCol, toRow, toCol)
		}
	}

	fmt.Print("\033[2J\033[H")
	fmt.Print(game.GetBoard().Render(game.GetPlayer1(), game.GetPlayer2()))
	fmt.Println(game.GetGameInfo())
	if game.GetWinner() != nil {
		fmt.Printf("Победитель: %s\n", game.GetWinner().GetInfo())
	}
}

func runMultiBoard(numBoards int) {
	fmt.Printf("Запущена симуляция на %d досках. Нажмите Enter для завершения.\n", numBoards)
	var wg sync.WaitGroup
	for i := 0; i < numBoards; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			game := model.NewGame(8, fmt.Sprintf("Белые%d", id), fmt.Sprintf("Чёрные%d", id))
			ticker := time.NewTicker(1 * time.Second)
			defer ticker.Stop()
			for {
				select {
				case <-stopChan:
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

	bufio.NewReader(os.Stdin).ReadBytes('\n')
	close(stopChan)
	wg.Wait()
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
	figs := board.FindFigures(color)
	for _, f := range figs {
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
