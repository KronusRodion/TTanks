package online

import (
	"fmt"
	"net"
)

type UDPClient struct {
	conn *net.UDPConn // UDP соединение
	addr *net.UDPAddr // Адрес сервера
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
		addr: addr,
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

// ReceiveResponse получает ответ от сервера
func (u *UDPClient) ReceiveResponse() (string, error) {
	buffer := make([]byte, 1024)
	n, _, err := u.conn.ReadFromUDP(buffer)
	if err != nil {
		return "", fmt.Errorf("failed to receive response: %w", err)
	}

	return string(buffer[:n]), nil
}

// Close закрывает соединение
func (u *UDPClient) Close() {
	u.conn.Close()
}
