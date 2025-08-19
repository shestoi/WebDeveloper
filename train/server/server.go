package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
)

func main() {
	// 1. Запускаем сервер на порту 8080
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		fmt.Println("Ошибка запуска сервера:", err)
		os.Exit(1)
	}
	defer listener.Close()

	fmt.Println("Server is listening on :8080")

	for {
		// 2. Ждём клиента
		conn, err := listener.Accept() //Ждать подключения клиента, вернуть net.Conn
		if err != nil {
			fmt.Println("Ошибка при подключении:", err)
			continue
		}
		fmt.Println("Client connected")

		// 3. Обработка клиента
		handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()
	reader := bufio.NewReader(conn)

	for {
		// 4. Читаем строку
		message, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Client disconnected")
			return
		}

		// 5. Убираем \n в конце
		message = message[:len(message)-1]

		fmt.Println("Received:", message)

		// 6. Отправляем обратно
		response := "Echo: " + message + "\n"
		_, err = conn.Write([]byte(response))
		if err != nil {
			fmt.Println("Ошибка при отправке:", err)
			return
		}
	}
}
