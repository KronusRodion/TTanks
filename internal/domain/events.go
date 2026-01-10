package domain

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
)

type Event interface {
	Data() ([]byte, error)
	Write(w io.Writer) error
	Type() EventType
}

type ShootEvent struct {
	ID        uint64
	PlayerID  uint64
	Timestamp int64
	Shoot     Shoot
}

func (s ShootEvent) Data() ([]byte, error) {
	buf := bytes.NewBuffer(make([]byte, 0, 1024))
	err := s.Write(buf)
	return buf.Bytes(), err
}

func (s ShootEvent) Type() EventType {
	return SHOOT
}

type TankEvent struct {
	ID        uint64
	PlayerID  uint64
	Timestamp int64
	Tank      Tank
}

func (t TankEvent) Data() ([]byte, error) {
	buf := bytes.NewBuffer(make([]byte, 0, 1024))
	err := t.Write(buf)
	return buf.Bytes(), err
}

func (t TankEvent) Type() EventType {
	return TANK
}

func ReadEvent(r io.Reader) (Event, error) {
	var id uint64
	err := binary.Read(r, binary.LittleEndian, &id)
	if err != nil {
		return nil, err
	}
	var playerID uint64
	err = binary.Read(r, binary.LittleEndian, &playerID)
	if err != nil {
		return nil, err
	}

	var timestamp int64
	err = binary.Read(r, binary.LittleEndian, &timestamp)
	if err != nil {
		return nil, err
	}
	var evType EventType
	err = binary.Read(r, binary.LittleEndian, &evType)
	if err != nil {
		return nil, err
	}
	var event Event
	switch evType {
	case TANK:
		var tank Tank
		err = binary.Read(r, binary.LittleEndian, &tank)
		if err != nil {
			return nil, err
		}
		event = TankEvent{ID: id, PlayerID: playerID, Timestamp: timestamp, Tank: tank}
	case SHOOT:
		var shoot Shoot
		var posX, posY int64 // или другой тип, в зависимости от Position
		err = binary.Read(r, binary.LittleEndian, &posX)
		if err != nil {
			return nil, err
		}
		err = binary.Read(r, binary.LittleEndian, &posY)
		if err != nil {
			return nil, err
		}
		shoot.Pos = Position{X: posX, Y: posY}

		// Читаем Direction
		err = binary.Read(r, binary.LittleEndian, &shoot.Direction)
		if err != nil {
			return nil, err
		}

		event = ShootEvent{ID: id, PlayerID: playerID, Timestamp: timestamp, Shoot: shoot}
	default:
		return nil, fmt.Errorf("unknown event type: %v", evType)
	}

	return event, nil
}

func (s ShootEvent) Write(w io.Writer) error {
	// Записываем ID
	err := binary.Write(w, binary.LittleEndian, s.ID)
	if err != nil {
		return err
	}

	// Записываем PlayerID
	err = binary.Write(w, binary.LittleEndian, s.PlayerID)
	if err != nil {
		return err
	}

	// Записываем Timestamp
	err = binary.Write(w, binary.LittleEndian, s.Timestamp)
	if err != nil {
		return err
	}

	// Записываем тип события (SHOOT)
	err = binary.Write(w, binary.LittleEndian, SHOOT)
	if err != nil {
		return err
	}

	// Записываем Shoot структуру
	// Сначала Position
	err = binary.Write(w, binary.LittleEndian, s.Shoot.Pos.X)
	if err != nil {
		return err
	}
	err = binary.Write(w, binary.LittleEndian, s.Shoot.Pos.Y)
	if err != nil {
		return err
	}

	err = binary.Write(w, binary.LittleEndian, s.Shoot.Direction)
	if err != nil {
		return err
	}

	return nil
}

func (t TankEvent) Write(w io.Writer) error {
	// Записываем общие поля
	err := binary.Write(w, binary.LittleEndian, t.ID)
	if err != nil {
		return err
	}

	err = binary.Write(w, binary.LittleEndian, t.PlayerID)
	if err != nil {
		return err
	}

	err = binary.Write(w, binary.LittleEndian, t.Timestamp)
	if err != nil {
		return err
	}

	// Записываем тип события (TANK)
	err = binary.Write(w, binary.LittleEndian, TANK)
	if err != nil {
		return err
	}

	// Записываем структуру Tank
	err = binary.Write(w, binary.LittleEndian, t.Tank.ID)
	if err != nil {
		return err
	}

	err = binary.Write(w, binary.LittleEndian, t.Tank.Pos.X)
	if err != nil {
		return err
	}
	err = binary.Write(w, binary.LittleEndian, t.Tank.Pos.Y)
	if err != nil {
		return err
	}
	err = binary.Write(w, binary.LittleEndian, t.Tank.Direction)
	if err != nil {
		return err
	}

	err = binary.Write(w, binary.LittleEndian, t.Tank.Char)
	if err != nil {
		return err
	}
	return nil
}
