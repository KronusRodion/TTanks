package domain

import "encoding/json"

type Event interface {
	Data() ([]byte, error)
}

type ShootEvent struct {
	ID        uint64
	PlayerID  uint64
	Timestamp int64
	Shoot     Shoot
}

func (s ShootEvent) Data() ([]byte, error) {
	return json.Marshal(s)
}

type TankEvent struct {
	ID        uint64
	PlayerID  uint64
	Timestamp int64
	DPos      Position
	Direction Direction
}

func (t TankEvent) Data() ([]byte, error) {
	return json.Marshal(t)
}
