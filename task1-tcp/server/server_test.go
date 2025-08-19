package main

import (
	"bufio"
	"net"
	"strings"
	"testing"
	"time"
)

// Запуск тестового сервера на отдельном порту
func startTestServer(t *testing.T) net.Listener {
	ln, err := net.Listen("tcp", "127.0.0.1:9090")
	if err != nil {
		t.Fatalf("Не удалось запустить тестовый сервер: %v", err)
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

func TestServerEcho(t *testing.T) {
	ln := startTestServer(t)
	defer ln.Close()

	// Подключаемся к тестовому серверу
	conn, err := net.Dial("tcp", "127.0.0.1:9090")
	if err != nil {
		t.Fatalf("Не удалось подключиться к серверу: %v", err)
	}
	defer conn.Close()

	// Отправляем сообщение
	testMsg := "hello\n"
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

	expected := "Echo: hello\n"
	if resp != expected {
		t.Errorf("Ожидалось %q, получено %q", expected, resp)
	}
}
