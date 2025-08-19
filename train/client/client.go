package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
)

func main() {
	// 1. Подключаемся к серверу
	conn, err := net.Dial("tcp", "localhost:8080")
	if err != nil {
		fmt.Println("Ошибка подключения:", err)
		os.Exit(1)
	}
	defer conn.Close()

	fmt.Println("Connected to server at localhost:8080")
	fmt.Println("Type messages to send to server (Ctrl+C to exit):")

	// 2. Настраиваем ввод с клавиатуры и чтение от сервера
	consoleReader := bufio.NewScanner(os.Stdin)
	serverReader := bufio.NewReader(conn)

	for {
		fmt.Print("> ")

		// 3. Читаем строку от пользователя
		if !consoleReader.Scan() {
			break
		}
		text := consoleReader.Text()

		// 4. Отправляем на сервер
		_, err = conn.Write([]byte(text + "\n"))
		if err != nil {
			fmt.Println("Ошибка отправки:", err)
			break
		}

		// 5. Читаем ответ от сервера
		response, err := serverReader.ReadString('\n')
		if err != nil {
			fmt.Println("Ошибка получения:", err)
			break
		}
		fmt.Print("Server response: " + response)
	}
}
