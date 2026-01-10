package domain

type Tank struct {
	ID   uint64
	Pos  Position
	Char rune
}

const (
	TankDown  = 'T'
	TankUp    = '⊥'
	TankLeft  = '⊣'
	TankRight = '⊢'
)
