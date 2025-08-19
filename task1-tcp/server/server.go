// server/server.go
package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
)

func main() {
	// 1. Запускаем сервер
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		fmt.Println("Ошибка запуска сервера:", err)
		os.Exit(1)
	}
	defer listener.Close()
	fmt.Println("Server is listening on :8080")

	for {
		// 2. Ждём клиента
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Ошибка при подключении:", err)
			continue
		}
		fmt.Println("Client connected")

		// 3. Обрабатываем клиента
		handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()

	reader := bufio.NewReader(conn)

	for {
		// Читаем строку до \n
		message, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Client disconnected")
			return
		}

		// Убираем лишние пробелы
		message = message[:len(message)-1]

		fmt.Println("Received:", message)

		// Отправляем обратно
		response := "Echo: " + message + "\n"
		_, err = conn.Write([]byte(response))
		if err != nil {
			fmt.Println("Ошибка при отправке:", err)
			return
		}
	}
}
