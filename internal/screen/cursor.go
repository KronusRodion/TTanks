package screen

import "fmt"

func MoveCursor(x, y int64) {
	// В Windows используем 1-based координаты напрямую
	fmt.Printf("\033[%d;%dH", y, x)
}


func HideCursor() {
	fmt.Print("\033[?25l")
}

func ShowCursor() {
	// ANSI escape code для показа курсора
	fmt.Print("\033[?25h")
}
