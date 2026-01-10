package color

import "fmt"


const (
	Red       = 196 // Красный
	Green     = 46  // Зеленый
)

func Set(colorCode int) {
	fmt.Printf("\033[38;5;%dm", colorCode)
}

func Reset() {
	fmt.Print("\033[0m") // Сбрасываем все стили (включая цвет)
}
