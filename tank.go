package main

import (
	"TTanks/internal/game"
	"TTanks/internal/online"
	"TTanks/internal/player"
	"TTanks/internal/screen"
	"TTanks/pkg/gen"
	"context"
	"log"
	"os"
	"runtime"
	"unsafe"

	"github.com/eiannone/keyboard"
	"golang.org/x/sys/windows"
)

const (
	width  = 20
	height = 15
)

type Position struct {
	x, y int
}

var (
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

func main() {
	client, err := online.NewUDPClient(":8080")
	if err != nil {
		log.Println(err)
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	startX := width / 2
	startY := height / 2

	module := online.NewModule(client)
	player := player.New(module, gen.ID(), int64(startX), int64(startY), width, height)
	// Инициализация консоли Windows
	initWindowsConsole()

	// Инициализируем клавиатуру
	if err := keyboard.Open(); err != nil {
		panic(err)
	}
	defer keyboard.Close()

	// Гарантируем показ курсора при выходе
	defer screen.ShowCursor()
	field := game.NewGameField(width, height, int64(terminalPosX), int64(terminalPosY), module)
	field.Great()
	field.Draw()
	go field.ListenUpdates(ctx)

	player.Play(ctx)
}
