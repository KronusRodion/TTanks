package domain

type Tank struct {
	ID        uint64
	Pos       Position
	Direction Direction
	Char      rune
}

const (
	TankDown  = 'T'
	TankUp    = '⊥'
	TankLeft  = '⊣'
	TankRight = '⊢'
)
