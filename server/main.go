package main

import (
	"TTanks/internal/domain"
	"bytes"
	"fmt"
	"log"
	"net"
	"sync"
	"time"
)

const (
	BUFFER_SIZE = 1024
	PORT        = ":8080"
	MAX_WORKERS = 10
)

type UDPServer struct {
	conn    *net.UDPConn
	quit    chan struct{}
	workers chan struct{}
	wg      sync.WaitGroup
}

func NewUDPServer(port string) (*UDPServer, error) {
	addr, err := net.ResolveUDPAddr("udp", port)
	if err != nil {
		return nil, fmt.Errorf("resolve UDP address: %w", err)
	}

	conn, err := net.ListenUDP("udp", addr)
	if err != nil {
		return nil, fmt.Errorf("listen UDP: %w", err)
	}

	return &UDPServer{
		conn:    conn,
		quit:    make(chan struct{}),
		workers: make(chan struct{}, MAX_WORKERS),
	}, nil
}

func (s *UDPServer) Start() {
	fmt.Printf("UDP Event Server started on %s\n", s.conn.LocalAddr())

	go s.handleConnections()
}

func (s *UDPServer) handleConnections() {
	buffer := make([]byte, BUFFER_SIZE)

	for {
		select {
		case <-s.quit:
			return
		default:
			s.conn.SetReadDeadline(time.Now().Add(1 * time.Second))

			n, addr, err := s.conn.ReadFromUDP(buffer)
			if err != nil {
				if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
					continue
				}
				fmt.Printf("Read error: %v\n", err)
				continue
			}

			// Захватываем слот воркера
			s.workers <- struct{}{}
			s.wg.Add(1)
			dataCopy := make([]byte, n)
    		copy(dataCopy, buffer[:n])

			// Обрабатываем пакет в горутине
			go func(data []byte, clientAddr *net.UDPAddr) {
				defer func() {
					<-s.workers
					s.wg.Done()
				}()

				s.handlePacket(data, clientAddr)
			}(dataCopy, addr)
		}
	}
}

func (s *UDPServer) handlePacket(data []byte, addr *net.UDPAddr) {
	reader := bytes.NewReader(data)

	event, err := domain.ReadEvent(reader)
	if err != nil {
		fmt.Printf("[%s] Failed to parse event: %v\n", addr.String(), err)
		return
	}

	// Обрабатываем событие
	s.processEvent(event, addr)
}

func (s *UDPServer) processEvent(event domain.Event, addr *net.UDPAddr) {
	switch e := event.(type) {
	case domain.TankEvent:
		fmt.Printf("[%s] TANK: Player %d moved to (%d, %d) facing %v at %d\n",
			addr.String(),
			e.PlayerID,
			e.Tank.Pos.X, e.Tank.Pos.Y,
			e.Tank.Direction,
			e.Timestamp)

		// Здесь можно добавить логику обработки движения танка
		// Например, обновление состояния игры

	case domain.ShootEvent:
		fmt.Printf("[%s] SHOOT: Player %d shot from (%d, %d) direction %v at %d\n",
			addr.String(),
			e.PlayerID,
			e.Shoot.Pos.X, e.Shoot.Pos.Y,
			e.Shoot.Direction,
			e.Timestamp,)

		// Здесь можно добавить логику обработки выстрела
		// Например, проверка попадания, создание снаряда

	default:
		fmt.Printf("[%s] Unknown event type\n", addr.String())
		return
	}
	eventData, err := event.Data()
	if err != nil {
		log.Println(err)
		return
	}
	_, err = s.conn.WriteToUDP(eventData, addr)
}


func (s *UDPServer) Stop() {
	close(s.quit)
	s.conn.Close()
	s.wg.Wait()
	fmt.Println("Server stopped")
}

func main() {
	// Создаем и запускаем сервер
	server, err := NewUDPServer(PORT)
	if err != nil {
		fmt.Printf("Failed to start server: %v\n", err)
		return
	}

	server.Start()

	// Ждем сигнала завершения (Ctrl+C)
	fmt.Println("Press Ctrl+C to stop the server")

	// Простой способ ожидания - можно заменить на обработку os.Signal
	select {}
}
