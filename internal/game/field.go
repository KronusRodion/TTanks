package game

import (
	"TTanks/internal/color"
	"TTanks/internal/domain"
	"TTanks/internal/screen"
	"context"
	"fmt"
	"os"
	"os/exec"
	"runtime"
)

type OnlineModule interface {
	Listen(context.Context) chan domain.Event
}

type GameField struct {
	ID           string
	width        int64
	height       int64
	field        map[int64]map[int64]rune     // Поле игры
	tanks        map[uint64]*domain.Tank  // Танки на поле
	shoots       map[string]*domain.Shoot // Снаряды на поле
	terminalPosX int64                      // Смещение по X в терминале
	terminalPosY int64                     // Смещение по Y в терминале
	module       OnlineModule
}

func NewGameField(width, height, terminalPosX, terminalPosY int64, module OnlineModule) *GameField {
	field := make(map[int64]map[int64]rune)
	for y := int64(0); y < height; y++ {
		field[y] = make(map[int64]rune)
		for x := int64(0); x < width; x++ {
			if y == 0 || y == height-1 || x == 0 || x == width-1 {
				field[y][x] = '#' // Границы
			} else {
				field[y][x] = ' ' // Пустое пространство
			}
		}
	}
	startX := width / 2
	startY := height / 2
	field[startY][startX] = 'T'

	return &GameField{
		ID:           "default",
		width:        width,
		height:       height,
		field:        field,
		tanks:        map[uint64]*domain.Tank{1234: {Pos: domain.Position{X: startX, Y: startY}}},
		shoots:       make(map[string]*domain.Shoot),
		terminalPosX: terminalPosX,
		terminalPosY: terminalPosY,
		module:       module,
	}
}

func clearScreen() {
	if runtime.GOOS == "windows" {
		cmd := exec.Command("cmd", "/c", "cls")
		cmd.Stdout = os.Stdout
		cmd.Run()
	} else {
		cmd := exec.Command("clear")
		cmd.Stdout = os.Stdout
		cmd.Run()
	}
}

func (g GameField) Great() {
	clearScreen()

	fmt.Println("=== ТАНКИ ===")
	fmt.Println("Управление: WASD (нажимайте без Enter!)")
	fmt.Println("Выход: ESC или Q")
	fmt.Println()

	for y := int64(0); y < g.height; y++ {
		for x := int64(0); x < g.width; x++ {
			fmt.Printf("%c", g.field[y][x])
		}
		fmt.Println()
	}

	screen.MoveCursor(1, g.terminalPosY+g.height+1)

	fmt.Println("Готово! Управляйте танком...")
}

func (g *GameField) Draw() {
	screen.HideCursor()
	fmt.Print("\033[s") // Сохраняем позицию курсора

	color.Reset()

	// Отрисовка игрового поля
	for y := int64(0); y < g.height; y++ {
		screen.MoveCursor(g.terminalPosX, g.terminalPosY+y)
		for x := int64(0); x < g.width; x++ {
			if g.field[y][x] != ' ' && g.field[y][x] != '#' {
				color.Set(color.Green) // Зеленый цвет для танка
				fmt.Printf("%c", g.field[y][x])
				color.Reset()
			} else {
				fmt.Printf("%c", g.field[y][x])
			}
		}
	}

	// Восстанавливаем позицию курсора
	fmt.Print("\033[u")
}

func (g *GameField) update(event domain.Event) {
	switch e := event.(type) {
	case domain.TankEvent:
		x, y := e.Tank.Pos.X, e.Tank.Pos.Y

		// Очищаем предыдущую позицию танка
		if tank, exists := g.tanks[e.PlayerID]; exists {
			oldX, oldY := tank.Pos.X, tank.Pos.Y
			g.field[oldY][oldX] = ' '
		}

		var dir rune
		switch e.Tank.Direction {
		case domain.UP:
			dir = domain.TankUp
		case domain.DOWN:
			dir = domain.TankDown
		case domain.LEFT:
			dir = domain.TankLeft
		case domain.RIGHT:
			dir = domain.TankRight
		default:
			dir = domain.TankDown
		}

		// Обновляем новую позицию
		if x >= 0 && x < g.width && y >= 0 && y < g.height {
			g.field[y][x] = dir
			g.tanks[e.PlayerID] = &domain.Tank{Pos: domain.Position{X: x, Y: y}}
		}
	}
}

func (g *GameField) ListenUpdates(ctx context.Context) {
	events := g.module.Listen(ctx)

	for event := range events {
		g.update(event)
		g.Draw()
	}

}
