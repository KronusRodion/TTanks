package online

import (
	"TTanks/internal/domain"
	"TTanks/internal/player"
	"context"
)

type Module struct {
	client *UDPClient
	events chan domain.Event
}

var _ player.OnlineModule = Module{}

func NewModule(client *UDPClient) Module {
	return Module{client: client, events: make(chan domain.Event, 1)}
}

func (m Module) SendEvent(event domain.Event) error {
	_, err := event.Data()
	if err != nil {
		return err
	}
	m.events <- event
	// return m.client.Send(data)
	return nil
}

func (m Module) Listen(ctx context.Context) chan domain.Event {
	go func() {
		<-ctx.Done()
		close(m.events)
	}()
	return m.events
}
