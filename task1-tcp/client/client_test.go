package main

import (
	"bufio"
	"net"
	"strings"
	"testing"
	"time"
)

// Вспомогательный тестовый сервер для клиента
func startEchoServer(t *testing.T) net.Listener {
	ln, err := net.Listen("tcp", "127.0.0.1:9091")
	if err != nil {
		t.Fatalf("Не удалось запустить сервер для теста клиента: %v", err)
	}
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				reader := bufio.NewReader(c)
				for {
					msg, err := reader.ReadString('\n')
					if err != nil {
						return
					}
					c.Write([]byte("Echo: " + strings.TrimSpace(msg) + "\n"))
				}
			}(conn)
		}
	}()
	return ln
}

func TestClientSendAndReceive(t *testing.T) {
	ln := startEchoServer(t)
	defer ln.Close()

	// Подключаемся как клиент
	conn, err := net.Dial("tcp", "127.0.0.1:9091")
	if err != nil {
		t.Fatalf("Не удалось подключиться к серверу: %v", err)
	}
	defer conn.Close()

	// Отправляем сообщение
	testMsg := "ping\n"
	_, err = conn.Write([]byte(testMsg))
	if err != nil {
		t.Fatalf("Ошибка при отправке данных: %v", err)
	}

	// Читаем ответ
	conn.SetReadDeadline(time.Now().Add(time.Second))
	resp, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		t.Fatalf("Ошибка при чтении ответа: %v", err)
	}

	expected := "Echo: ping\n"
	if resp != expected {
		t.Errorf("Ожидалось %q, получено %q", expected, resp)
	}
}
