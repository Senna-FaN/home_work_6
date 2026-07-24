package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"time"

	"home_work_6/internal/model"
	"home_work_6/internal/service"
)

func main() {
	rand.Seed(time.Now().UnixNano())
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Введите размер шахматной доски: ")
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)
	size, err := strconv.Atoi(input)
	if err != nil || size <= 0 {
		fmt.Println("Ошибка: введите положительное целое число")
		return
	}

	fmt.Print("Введите имя первого игрока (белые): ")
	p1, _ := reader.ReadString('\n')
	p1 = strings.TrimSpace(p1)
	if p1 == "" {
		p1 = "Игрок 1"
	}

	fmt.Print("Введите имя второго игрока (чёрные): ")
	p2, _ := reader.ReadString('\n')
	p2 = strings.TrimSpace(p2)
	if p2 == "" {
		p2 = "Игрок 2"
	}

	game := model.NewGame(size, p1, p2)

	// Фоновая генерация случайных сущностей каждые 15 секунд
	go func() {
		ticker := time.NewTicker(15 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			service.GenerateAndStore()
		}
	}()

	// Основной игровой цикл
	for !game.IsOver() {
		// Очистка экрана и вывод доски
		fmt.Print("\033[2J\033[H")
		board := game.GetBoard()
		fmt.Print(board.Render(game.GetPlayer1(), game.GetPlayer2()))
		fmt.Printf("\nХодят: %s\n", game.GetCurrentPlayer().GetInfo())
		fmt.Print("Введите ход (например, E2 E4), 'сдался' или 'автоход <укажите число ходов>': ")
		cmd, _ := reader.ReadString('\n')
		cmd = strings.TrimSpace(cmd)
		cmdLower := strings.ToLower(cmd)

		switch {
		case cmdLower == "сдался":
			game.EndGame(game.GetOpponent())
			continue
		case strings.HasPrefix(cmdLower, "автоход"):
			parts := strings.Fields(cmd)
			if len(parts) != 2 {
				fmt.Println("Неверный формат. Используйте: автоход <число>")
				time.Sleep(1 * time.Second)
				continue
			}
			n, err := strconv.Atoi(parts[1])
			if err != nil || n <= 0 {
				fmt.Println("Введите положительное число ходов.")
				time.Sleep(1 * time.Second)
				continue
			}
			curPlayer := game.GetCurrentPlayer()
			for i := 0; i < n && !game.IsOver(); i++ {
				figures := board.FindFigures(curPlayer.GetColor())
				if len(figures) == 0 {
					fmt.Println("У текущего игрока не осталось фигур!")
					game.EndGame(game.GetOpponent())
					break
				}
				from := figures[rand.Intn(len(figures))]
				toRow := rand.Intn(size)
				toCol := rand.Intn(size)
				if game.AddMove(curPlayer, from[0], from[1], toRow, toCol) {
					fmt.Print("\033[2J\033[H")
					fmt.Print(board.Render(game.GetPlayer1(), game.GetPlayer2()))
					fmt.Printf("Автоход %d/%d\n", i+1, n)
					delay := 2 + rand.Intn(3) // 2, 3 или 4 секунды
					time.Sleep(time.Duration(delay) * time.Second)
				}
			}
			continue
		default:
			fromRow, fromCol, toRow, toCol, err := parseMove(cmd, size)
			if err != nil {
				fmt.Println("Ошибка:", err)
				time.Sleep(1 * time.Second)
				continue
			}
			curPlayer := game.GetCurrentPlayer()
			fig := board.GetCell(fromRow, fromCol)
			if fig == " " {
				fmt.Println("На начальной клетке нет фигуры.")
				time.Sleep(1 * time.Second)
				continue
			}
			// Проверка, что фигура принадлежит текущему игроку
			valid := false
			for _, f := range board.FindFigures(curPlayer.GetColor()) {
				if f[0] == fromRow && f[1] == fromCol {
					valid = true
					break
				}
			}
			if !valid {
				fmt.Println("Это не ваша фигура!")
				time.Sleep(1 * time.Second)
				continue
			}
			if !game.AddMove(curPlayer, fromRow, fromCol, toRow, toCol) {
				fmt.Println("Не удалось выполнить ход.")
				time.Sleep(1 * time.Second)
			}
		}
	}

	// Финальный вывод после завершения игры
	fmt.Print("\033[2J\033[H")
	fmt.Print(game.GetBoard().Render(game.GetPlayer1(), game.GetPlayer2()))
	fmt.Println(game.GetGameInfo())
	if game.GetWinner() != nil {
		fmt.Printf("Победитель: %s\n", game.GetWinner().GetInfo())
	}
}

func parseMove(input string, size int) (fromRow, fromCol, toRow, toCol int, err error) {
	parts := strings.Fields(input)
	if len(parts) != 2 {
		err = fmt.Errorf("нужно два поля: <буква><цифра> <буква><цифра>")
		return
	}
	fromRow, fromCol, err = parseCell(parts[0], size)
	if err != nil {
		return
	}
	toRow, toCol, err = parseCell(parts[1], size)
	return
}

func parseCell(s string, size int) (row, col int, err error) {
	if len(s) < 2 {
		err = fmt.Errorf("неверный формат клетки: %s", s)
		return
	}
	letter := strings.ToUpper(string(s[0]))
	col = int(letter[0] - 'A')
	if col < 0 || col >= size {
		err = fmt.Errorf("буква %c вне допустимого диапазона", letter[0])
		return
	}
	row, err = strconv.Atoi(s[1:])
	if err != nil {
		return
	}
	// Преобразование шахматной нотации: 1 -> нижняя строка (size-1), size -> верхняя (0)
	row = size - row
	if row < 0 || row >= size {
		err = fmt.Errorf("цифра %d вне допустимого диапазона", size-row)
	}
	return
}
