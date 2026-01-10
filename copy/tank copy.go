package main

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"time"
	"unsafe"

	"github.com/eiannone/keyboard"
	"golang.org/x/sys/windows"
)

func setColor(colorCode int) {
	fmt.Printf("\033[38;5;%dm", colorCode)
}

func resetColor() {
	fmt.Print("\033[0m") // Сбрасываем все стили (включая цвет)
}

const (
	width  = 20
	height = 15
	empty  = ' '
	wall   = '#'

	tankDown  = 'T' // Обычная буква T
	tankUp    = '⊥' // Перевёрнутая T
	tankLeft  = '⊣' // Повёрнутая влево T
	tankRight = '⊢'
	red  = 196 // Красный
	green  = 46 // Зеленый

)

type Position struct {
	x, y int
}

var (
	tank         = 'T'
	gameField    [height][width]rune
	tankPos      Position
	lastTank     Position
	firstDraw    = true
	terminalPosY = 5 // Строка в терминале, где начинается игровое поле (1-based)
	terminalPosX = 1 // Колонка в терминале, где начинается игровое поле (1-based)
)

func initWindowsConsole() {
	if runtime.GOOS != "windows" {
		return
	}

	kernel32 := windows.NewLazySystemDLL("kernel32.dll")
	setConsoleMode := kernel32.NewProc("SetConsoleMode")
	getConsoleMode := kernel32.NewProc("GetConsoleMode")

	handle := windows.Handle(os.Stdout.Fd())
	var mode uint32
	getConsoleMode.Call(uintptr(handle), uintptr(unsafe.Pointer(&mode)))

	// Включаем поддержку VT (ANSI escape codes)
	mode |= 0x4 // ENABLE_VIRTUAL_TERMINAL_PROCESSING
	setConsoleMode.Call(uintptr(handle), uintptr(mode))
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

func moveCursor(x, y int) {
	// В Windows используем 1-based координаты напрямую
	fmt.Printf("\033[%d;%dH", y, x)
}

func moveCursorToField(x, y int) {
	moveCursor(terminalPosX+x, terminalPosY+y)
}

func hideCursor() {
	fmt.Print("\033[?25l")
}

func showCursor() {
	// ANSI escape code для показа курсора
	fmt.Print("\033[?25h")
}

func initGame() {
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			if y == 0 || y == height-1 || x == 0 || x == width-1 {
				gameField[y][x] = wall
			} else {
				gameField[y][x] = empty
			}
		}
	}
	tankPos = Position{width / 2, height / 2}
	lastTank = tankPos
	gameField[tankPos.y][tankPos.x] = tank
}

func drawGame() {
	if firstDraw {
		clearScreen()

		fmt.Println("=== ТАНКИ ===")
		fmt.Println("Управление: WASD (нажимайте без Enter!)")
		fmt.Println("Выход: ESC или Q")
		fmt.Println()

		for y := 0; y < height; y++ {
			for x := 0; x < width; x++ {
				fmt.Printf("%c", gameField[y][x])
			}
			fmt.Println()
		}

		firstDraw = false
		moveCursor(1, terminalPosY+height+1)

		fmt.Println("Готово! Управляйте танком...")
		lastTank = tankPos

	} else {
		hideCursor()
		fmt.Print("\033[s")

		// Стираем старый танк
		moveCursorToField(lastTank.x, lastTank.y)
		fmt.Printf("%c", empty)
		hideCursor()
		// Рисуем новый танк
		moveCursorToField(tankPos.x, tankPos.y)
		fmt.Printf("%c", tank)
		hideCursor()
		fmt.Print("\033[u")
	}
}

func moveTank(dx, dy int) bool {
	newX := tankPos.x + dx
	newY := tankPos.y + dy

	if newX <= 0 || newX >= width-1 || newY <= 0 || newY >= height-1 {
		return false
	}

	gameField[tankPos.y][tankPos.x] = empty
	gameField[newY][newX] = tank

	lastTank = tankPos
	tankPos = Position{newX, newY}

	return true
}

func main() {
	// Инициализация консоли Windows
	initWindowsConsole()

	// Инициализируем клавиатуру
	if err := keyboard.Open(); err != nil {
		panic(err)
	}
	defer keyboard.Close()

	// Гарантируем показ курсора при выходе
	defer showCursor()

	initGame()
	drawGame()

	// Канал для событий клавиатуры
	keyEvents := make(chan keyboard.KeyEvent, 10)

	// Запускаем горутину для чтения клавиш
	go func() {
		for {
			char, key, err := keyboard.GetKey()
			if err != nil {
				close(keyEvents)
				return
			}
			keyEvents <- keyboard.KeyEvent{Key: key, Rune: char}
		}
	}()

	// Основной игровой цикл
	for {
		select {
		case event, ok := <-keyEvents:
			if !ok {
				return
			}

			moved := false
			setColor(green)
			// Обрабатываем нажатия
			switch {
			case event.Rune == 'w' || event.Rune == 'W' || event.Key == keyboard.KeyArrowUp:
				tank = tankUp
				moved = moveTank(0, -1)
			case event.Rune == 's' || event.Rune == 'S' || event.Key == keyboard.KeyArrowDown:
				tank = tankDown
				moved = moveTank(0, 1)
			case event.Rune == 'a' || event.Rune == 'A' || event.Key == keyboard.KeyArrowLeft:
				tank = tankLeft
				moved = moveTank(-1, 0)
			case event.Rune == 'd' || event.Rune == 'D' || event.Key == keyboard.KeyArrowRight:
				tank = tankRight
				moved = moveTank(1, 0)
			case event.Rune == 'q' || event.Rune == 'Q' || event.Key == keyboard.KeyEsc:
				showCursor()
				clearScreen()
				fmt.Println("Игра завершена!")
				return
			}

			if moved {
				drawGame()
			}
			resetColor()
			
		default:
			time.Sleep(10 * time.Millisecond)
		}
	}
}
