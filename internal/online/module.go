package online

import (
	"TTanks/internal/domain"
	"TTanks/internal/player"
	"bytes"
	"context"
	"log"
)

type Module struct {
	client *UDPClient
}

var _ player.OnlineModule = Module{}

func NewModule(client *UDPClient) Module {
	return Module{client: client}
}

func (m Module) SendEvent(event domain.Event) error {
	buf := bytes.NewBuffer(make([]byte, 0, 1024))
	err := event.Write(buf)
	if err != nil {
		return err
	}

	return m.client.Send(buf.Bytes())
}

func (m Module) Listen(ctx context.Context) chan domain.Event {
	events := make(chan domain.Event, 1)

	eventsChan := m.client.ReceiveUpdates(ctx)

	go func ()  {
		for data := range eventsChan {
			r := bytes.NewReader(data)
			event, err := domain.ReadEvent(r)
			if err != nil {
				log.Println(err)
				continue
			}
			select {
			case <- ctx.Done():
				return
			case events <- event:
			}
		}	
	}()

	return events
}
