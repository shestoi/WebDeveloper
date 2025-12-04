package main

import (
	"context"
	"fmt"
	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"strconv"
)

func getAllBooks(c *fiber.Ctx, db *pgxpool.Pool) error {
	query := `
        SELECT b.id, b.title, b.author_id, a.name 
        FROM books b 
        JOIN authors a ON a.id = b.author_id
        ORDER BY b.id`

	rows, err := db.Query(context.Background(), query)
	if err != nil {
		c.Status(500).JSON(fiber.Map{
			"error": "Ошибка базы данных: " + err.Error(),
		})
	}
	defer rows.Close()

	books := make([]Book, 0)

	for rows.Next() {
		var book Book

		err := rows.Scan(&book.ID, &book.Title, &book.AuthorID, &book.AuthorName)

		if err != nil {
			return c.Status(500).JSON(fiber.Map{
				"error": "Ошибка чтения данных: " + err.Error(),
			})
		}
		books = append(books, book)
	}
	return c.JSON(fiber.Map{"bookCount": len(books), "books": books})
}

// searchBooks - поиск книг по названию или автору
func searchBooks(c *fiber.Ctx, db *pgxpool.Pool) error {
	// Получаем параметры из URL
	// Например: /books?title=война  или /books?author=толстой
	title := c.Query("title")
	author := c.Query("author")

	// Проверяем, что хотя бы один параметр передан
	if title == "" && author == "" {
		return c.Status(400).JSON(fiber.Map{
			"error": "Нужно указать title или author для поиска",
		})
	}

	// SQL запрос для поиска
	query := `
		SELECT b.id, b.title, b.author_id, a.name as author_name, 
		       b.publication_year, b.isbn, b.price
		FROM books b
		JOIN authors a ON b.author_id = a.id
		WHERE 1=1
	`

	// Аргументы для запроса (защита от SQL-инъекций)
	args := []interface{}{}
	argCount := 0

	// Если передан title - добавляем в запрос
	if title != "" {
		argCount++
		query += fmt.Sprintf(" AND b.title ILIKE $%d", argCount)
		args = append(args, "%"+title+"%") // % значит "любые символы до и после"
	}

	// Если передан author - добавляем в запрос
	if author != "" {
		argCount++
		query += fmt.Sprintf(" AND a.name ILIKE $%d", argCount)
		args = append(args, "%"+author+"%")
	}

	// Выполняем запрос к базе данных
	rows, err := db.Query(context.Background(), query, args...)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Ошибка базы данных: " + err.Error(),
		})
	}
	defer rows.Close()

	// Собираем результаты в массив
	books := []Book{}
	for rows.Next() {
		var book Book
		err := rows.Scan(
			&book.ID, &book.Title, &book.AuthorID, &book.AuthorName,
			&book.PublicationYear, &book.ISBN, &book.Price,
		)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{
				"error": "Ошибка чтения данных: " + err.Error(),
			})
		}
		books = append(books, book)
	}

	// Возвращаем найденные книги
	return c.JSON(books)
}

// createBook - создание новой книги
func createBook(c *fiber.Ctx, db *pgxpool.Pool) error {
	// Создаем переменную для данных из запроса
	var request CreateBookRequest

	// Парсим JSON из тела запроса
	if err := c.BodyParser(&request); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Неверный JSON формат: " + err.Error(),
		})
	}

	// Проверяем обязательные поля
	if request.Title == "" {
		return c.Status(400).JSON(fiber.Map{
			"error": "Название книги обязательно",
		})
	}
	if request.AuthorID == 0 {
		return c.Status(400).JSON(fiber.Map{
			"error": "Author ID обязателен",
		})
	}

	// SQL запрос для вставки новой книги
	query := `
		INSERT INTO books (title, author_id, publication_year, isbn, price)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id
	`

	// Выполняем запрос
	var bookID int
	err := db.QueryRow(context.Background(), query,
		request.Title, request.AuthorID, request.PublicationYear,
		request.ISBN, request.Price,
	).Scan(&bookID)

	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Ошибка при создании книги: " + err.Error(),
		})
	}

	// Возвращаем успешный ответ
	return c.Status(201).JSON(fiber.Map{
		"message": "Книга создана",
		"id":      bookID,
	})
}

// deleteBook - удаление книги по ID
func deleteBook(c *fiber.Ctx, db *pgxpool.Pool) error {
	// Получаем ID книги из URL
	// Например: DELETE /books/123
	idStr := c.Params("id")

	// Преобразуем строку в число
	bookID, err := strconv.Atoi(idStr)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "ID должен быть числом",
		})
	}

	// SQL запрос для удаления
	query := "DELETE FROM books WHERE id = $1"

	// Выполняем запрос
	result, err := db.Exec(context.Background(), query, bookID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Ошибка при удалении: " + err.Error(),
		})
	}

	// Проверяем, была ли удалена хоть одна книга
	if result.RowsAffected() == 0 {
		return c.Status(404).JSON(fiber.Map{
			"error": "Книга с ID " + idStr + " не найдена",
		})
	}

	// Возвращаем успешный ответ (без содержимого)
	return c.SendStatus(204)
}
