package online

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"time"
)

type UDPClient struct {
	conn *net.UDPConn // UDP соединение
	Addr *net.UDPAddr // Адрес сервера
}

// NewUDPClient создает новый UDP клиент
func NewUDPClient(serverAddress string) (*UDPClient, error) {
	addr, err := net.ResolveUDPAddr("udp", serverAddress)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve UDP address: %w", err)
	}

	conn, err := net.DialUDP("udp", nil, addr)
	if err != nil {
		return nil, fmt.Errorf("failed to dial UDP: %w", err)
	}

	return &UDPClient{
		conn: conn,
		Addr: addr,
	}, nil
}

// SendEvent отправляет событие на сервер
func (u *UDPClient) Send(data []byte) error {
	_, err := u.conn.Write(data)
	if err != nil {
		return fmt.Errorf("failed to send data: %w", err)
	}
	return nil
}

// ReceiveUpdates получает ответ от сервера
func (u *UDPClient) ReceiveUpdates(ctx context.Context) chan []byte {
	bufChan := make(chan []byte, 10) // Увеличиваем буфер канала

	go func() {
		defer close(bufChan)

		buffer := make([]byte, 10240)

		for {
			select {
			case <-ctx.Done():
				return
			default:
				// Устанавливаем разумный таймаут
				u.conn.SetReadDeadline(time.Now().Add(100 * time.Millisecond))
				// Получаем количество прочитанных байт и адрес
				n, _, err := u.conn.ReadFrom(buffer)
				if err != nil {
					if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
						continue
					}
					if errors.Is(err, net.ErrClosed) {
						return
					}
					log.Printf("Read error: %v\n", err)
					continue
				}
				if n == 0 {
					continue
				}

				// Создаем срез точного размера и копируем только прочитанные данные
				eventData := make([]byte, n)
				copy(eventData, buffer[:n])

				// Пытаемся отправить данные с таймаутом
				select {
				case <-ctx.Done():
					return
				case bufChan <- eventData:
				}
			}
		}
	}()

	return bufChan
}

// Close закрывает соединение
func (u *UDPClient) Close() {
	u.conn.Close()
}
