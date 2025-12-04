package main

import (
	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
)

// setupRoutes - это функция где мы "регистрируем" все наши URL адреса
func setupRoutes(app *fiber.App, db *pgxpool.Pool) {
	// 📚 Роуты для книг

	// GET /all-books - получить ВСЕ книги (для тестирования)
	app.Get("/all-books", func(c *fiber.Ctx) error {
		return getAllBooks(c, db)
	})

	// GET /books?title=... - поиск книг по названию
	app.Get("/books", func(c *fiber.Ctx) error {
		return searchBooks(c, db)
	})

	// POST /books - добавление новой книги
	app.Post("/books", func(c *fiber.Ctx) error {
		return createBook(c, db)
	})

	// DELETE /books/:id - удаление книги по ID
	app.Delete("/books/:id", func(c *fiber.Ctx) error {
		return deleteBook(c, db)
	})
}
