package main

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
)

func createTables(db *pgxpool.Pool) error {
	sqlBytes, err := os.ReadFile("schema.sql")
	if err != nil {
		return fmt.Errorf("reading schema file: %w", err)
	}

	// 2. Преобразуем в строку
	sql := string(sqlBytes)

	// 3. Выполняем SQL запрос
	_, err = db.Exec(context.Background(), sql)
	if err != nil {
		return fmt.Errorf("creating tables: %w", err)
	}

	fmt.Println("Tables created successfully!")
	return nil
}
func main() {
	// Загружаем переменные окружения из .env файла
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	// Создаем новое приложение Fiber
	app := fiber.New()

	// Подключаемся к базе данных
	db, err := connectDB()
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	createTables(db)

	//addTestData(db)

	// Настраиваем маршруты
	setupRoutes(app, db)

	// Запускаем сервер на порту 8080
	log.Println("Server starting on :8080")
	app.Listen(":8080")
}

func addTestData(db *pgxpool.Pool) {
	// Очищаем существующие данные
	_, err := db.Exec(context.Background(), "DELETE FROM authors")
	if err != nil {
		log.Fatal(err)
	}
	_, err = db.Exec(context.Background(), "DELETE FROM books")
	if err != nil {
		log.Fatal(err)
	}

	// Добавляем авторов
	authors := []string{"Лев Толстой", "Федор Достоевский", "Антон Чехов", "Александр Пушкин", "Михаил Лермонтов"}

	for _, author := range authors {
		db.Exec(context.Background(), "INSERT INTO authors (name) VALUES ($1) ON CONFLICT DO NOTHING", author)
	}

	// Добавляем книги
	books := []struct {
		title    string
		authorID int
		year     int
	}{
		{"Война и мир", 1, 1869},
		{"Анна Каренина", 1, 1877},
		{"Преступление и наказание", 2, 1866},
		{"Идиот", 2, 1869},
		{"Вишневый сад", 3, 1904},
		{"Евгений Онегин", 4, 1833},
		{"Герой нашего времени", 5, 1840},
	}
	nextId := 1
	for _, book := range books {
		db.Exec(context.Background(),
			"INSERT INTO books (id, title, author_id, publication_year) VALUES ($1, $2, $3, $4) ON CONFLICT DO NOTHING",
			nextId, book.title, book.authorID, book.year)
		nextId++
	}

	fmt.Println("✅ Тестовые данные добавлены!")
}
