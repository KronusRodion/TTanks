package domain


type EventType byte

const (
	TANK = EventType(0)
	SHOOT = EventType(1)
)