package player

import (
	"TTanks/internal/domain"
	"TTanks/internal/screen"
	"TTanks/pkg/gen"
	"context"
	"fmt"
	"log"
	"time"

	"github.com/eiannone/keyboard"
)

type OnlineModule interface {
	SendEvent(domain.Event) error
}

type Player struct {
	ID          uint64
	Online      OnlineModule
	tankID      uint64
	position    domain.Position
	fieldWidth  int64
	fieldHeight int64
}

func New(onlineModule OnlineModule, tankID uint64, x, y, width, height int64) Player {
	return Player{ID: 1234, Online: onlineModule, tankID: tankID, position: domain.Position{X: x, Y: y}, fieldWidth: width, fieldHeight: height}
}

func (p *Player) Play(ctx context.Context) {
	keyEvents := make(chan keyboard.KeyEvent, 10)

	go func() {
		for {
			select {
			case <-ctx.Done():
				close(keyEvents)
				return
			default:
			}
			char, key, err := keyboard.GetKey()
			if err != nil {
				close(keyEvents)
				return
			}
			keyEvents <- keyboard.KeyEvent{Key: key, Rune: char}
		}
	}()

	for {
		select {
		case event, ok := <-keyEvents:
			if !ok {
				log.Println("Канал закрыт")
				return
			}
			switch {
			case event.Rune == 'w' || event.Key == keyboard.KeyArrowUp:
				p.moveTank(0, -1, domain.UP)
			case event.Rune == 's' || event.Key == keyboard.KeyArrowDown:
				p.moveTank(0, 1, domain.DOWN)
			case event.Rune == 'a' || event.Key == keyboard.KeyArrowLeft:
				p.moveTank(-1, 0, domain.LEFT)
			case event.Rune == 'd' || event.Key == keyboard.KeyArrowRight:
				p.moveTank(1, 0, domain.RIGHT)
			case event.Rune == 'q' || event.Rune == 'Q' || event.Key == keyboard.KeyEsc:
				screen.ShowCursor()
				fmt.Println("Игра завершена!")
				return
			}
		default:
			time.Sleep(10 * time.Millisecond)
		}
	}
}

func (p *Player) moveTank(dx, dy int64, direction domain.Direction) {
	// Обновляем позицию
	p.position.X += dx
	p.position.Y += dy

	// Проверяем границы поля
	if p.position.X < 1 {
		p.position.X = 1
	}
	if p.position.Y < 1 {
		p.position.Y = 1
	}
	if p.position.X >= p.fieldWidth-1 {
		p.position.X = p.fieldWidth - 2
	}
	if p.position.Y >= p.fieldHeight-1 {
		p.position.Y = p.fieldHeight - 2
	}

	// Создаем событие с новой позицией и направлением
	eventId := gen.ID()
	event := domain.TankEvent{
		ID:        eventId,
		PlayerID:  p.ID,
		Timestamp: time.Now().Unix(),
		Tank: domain.Tank{ID: p.tankID, Pos: p.position, Direction: direction},
	}

	// Отправляем событие
	err := p.Online.SendEvent(event)
	if err != nil {
		log.Println("Failed to send event:", err)
		return
	}
}
