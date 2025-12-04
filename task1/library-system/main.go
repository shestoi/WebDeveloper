package main

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"log"
	"os"
	"strings"
	"time"
)

// TODO: Добавьте структуры для работы с данными
type Author struct {
	ID        int
	Name      string
	BirthYear *int
	Country   *string
}

type Book struct {
	ID              int
	Title           string
	AuthorID        int
	PublicationYear *int
	ISBN            *string
	Price           *float64
}

type Reader struct {
	ID               int
	Name             string
	Email            string    // Должен быть NOT NULL, так что без указателя
	RegistrationDate time.Time // Дата регистрации
}

type Loan struct {
	ID         int
	BookID     int
	ReaderID   int
	LoanDate   time.Time  // Дата выдачи книги
	ReturnDate *time.Time // Может быть NULL (книга еще не возвращена)
}

// Вспомогательные функции для создания указателей
func intPtr(i int) *int {
	return &i
}

func stringPtr(s string) *string {
	return &s
}
func float64Ptr(f float64) *float64 {
	return &f
}

// TODO: Реализуйте функцию подключения к БД
func connectDB() (*pgxpool.Pool, error) {
	// TODO: Используйте переменные окружения для подключения
	dsn := "postgres://localhost:5432/library_db?sslmode=disable"
	// os.Getenv("DATABASE_URL")
	return pgxpool.New(context.Background(), dsn)
}

// TODO: Реализуйте функцию создания таблиц
func createTables(db *pgxpool.Pool) error {
	// TODO: Прочитайте и выполните SQL из файла schema.sql
	// 1. Читаем SQL из файла schema.sql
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

// TODO: Реализуйте функцию добавления автора
func addAuthor(db *pgxpool.Pool, author Author) (int, error) {
	// TODO: Вставьте автора и верните его ID

	var id int

	// SQL запрос для вставки автора и возврата его ID
	query := `
		INSERT INTO authors (name, birth_year, country) 
		VALUES ($1, $2, $3) 
		RETURNING id
	`

	// Выполняем запрос
	err := db.QueryRow(context.Background(), query,
		author.Name,
		author.BirthYear,
		author.Country,
	).Scan(&id)

	if err != nil {
		return 0, fmt.Errorf("inserting author: %w", err)
	}

	return id, nil
}

// TODO: Реализуйте функцию добавления книги
func addBook(db *pgxpool.Pool, book Book) (int, error) {
	// TODO: Вставьте книгу и верните её ID
	// Проверяем что автор существует
	var authorExists bool
	err := db.QueryRow(context.Background(),
		"SELECT EXISTS(SELECT 1 FROM authors WHERE id = $1)",
		book.AuthorID,
	).Scan(&authorExists)

	if err != nil {
		return 0, fmt.Errorf("checking author: %w", err)
	}
	if !authorExists {
		return 0, fmt.Errorf("author with ID %d does not exist", book.AuthorID)
	}

	// Добавляем книгу
	var id int
	query := `
		INSERT INTO books (title, author_id, publication_year, isbn, price) 
		VALUES ($1, $2, $3, $4, $5) 
		RETURNING id
	`

	err = db.QueryRow(context.Background(), query,
		book.Title, book.AuthorID, book.PublicationYear, book.ISBN, book.Price,
	).Scan(&id)

	if err != nil {
		return 0, fmt.Errorf("inserting book: %w", err)
	}

	return id, nil
}

// TODO: Реализуйте функцию поиска книг по автору
// Функция поиска всех книг указанного автора
func findBooksByAuthor(db *pgxpool.Pool, authorID int) ([]Book, error) {
	// 1. Создаем пустой слайс (массив) для хранения найденных книг
	var books []Book

	// 2. SQL запрос с JOIN для соединения таблиц книг и авторов
	query := `
        SELECT b.id, b.title, b.author_id, b.publication_year, b.isbn, b.price
        FROM books b
        JOIN authors a ON b.author_id = a.id
        WHERE a.id = $1
        ORDER BY b.publication_year DESC
    `

	// 3. Выполняем запрос и получаем все строки результата
	rows, err := db.Query(context.Background(), query, authorID)
	if err != nil {
		return nil, fmt.Errorf("searching books: %w", err)
	}
	// 4. Важно! Закрываем rows когда функция завершится
	defer rows.Close()

	// 5. Читаем каждую строку результата
	for rows.Next() {
		var book Book

		// 6. Сканируем данные из строки в структуру Book
		err := rows.Scan(
			&book.ID,
			&book.Title,
			&book.AuthorID,
			&book.PublicationYear,
			&book.ISBN,
			&book.Price,
		)
		if err != nil {
			return nil, fmt.Errorf("scanning book row: %w", err)
		}

		// 7. Добавляем книгу в наш слайс
		books = append(books, book)
	}

	// 8. Проверяем не было ли ошибок во время чтения строк
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("reading book rows: %w", err)
	}

	// 9. Возвращаем найденные книги
	return books, nil
}

// TODO: Реализуйте функцию подсчета книг по годам

func countBooksByYear(db *pgxpool.Pool) (map[int]int, error) {
	// 1. Создаем пустой словарь
	results := make(map[int]int)

	// 2. SQL запрос
	query := `
        SELECT publication_year, COUNT(*) as book_count
        FROM books 
        WHERE publication_year IS NOT NULL
        GROUP BY publication_year 
        ORDER BY publication_year DESC
    `

	// 3. Выполняем запрос
	rows, err := db.Query(context.Background(), query)
	if err != nil {
		return nil, fmt.Errorf("counting books by year: %w", err)
	}
	defer rows.Close()

	// 4. Читаем строки
	for rows.Next() {
		var year int
		var count int

		// Сканируем прямо в переменные
		err := rows.Scan(&year, &count)
		if err != nil {
			return nil, fmt.Errorf("scanning year count row: %w", err)
		}

		// Добавляем в словарь: год -> количество
		results[year] = count
	}

	return results, nil
}

// TODO: Реализуйте функцию обновления информации о книге
// Функция обновляет информацию о книге по её ID
func updateBook(db *pgxpool.Pool, bookID int, updates map[string]interface{}) error {
	// 1. Начинаем собирать SQL запрос
	query := "UPDATE books SET "

	// 2. Подготавливаем параметры для запроса
	params := []interface{}{}
	paramCount := 1

	// 3. Проходим по всем полям которые нужно обновить
	for field, value := range updates {
		// Добавляем поле в запрос: title = $1, price = $2 и т.д.
		query += fmt.Sprintf("%s = $%d, ", field, paramCount)
		params = append(params, value)
		paramCount++
	}

	// 4. Убираем последнюю запятую и добавляем условие WHERE
	query = strings.TrimSuffix(query, ", ")
	query += fmt.Sprintf(" WHERE id = $%d", paramCount)
	params = append(params, bookID)

	// 5. Выполняем запрос
	result, err := db.Exec(context.Background(), query, params...)
	if err != nil {
		return fmt.Errorf("updating book: %w", err)
	}

	// 6. Проверяем что книга действительно была обновлена
	rowsAffected := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("book with ID %d not found", bookID)
	}

	return nil
}

// TODO: Реализуйте функцию удаления книги
// Дополнительная проверка - нет ли выданных книг
func deleteBook(db *pgxpool.Pool, bookID int) error {
	// Проверяем нет ли активных выдач этой книги
	var hasLoans bool
	err := db.QueryRow(context.Background(),
		"SELECT EXISTS(SELECT 1 FROM loans WHERE book_id = $1 AND return_date IS NULL)",
		bookID,
	).Scan(&hasLoans)

	if err != nil {
		return fmt.Errorf("checking loans: %w", err)
	}

	if hasLoans {
		return fmt.Errorf("cannot delete book with ID %d - it is currently on loan", bookID)
	}

	// Если нет активных выдач - удаляем
	result, err := db.Exec(context.Background(), "DELETE FROM books WHERE id = $1", bookID)
	if err != nil {
		return fmt.Errorf("deleting book: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("book with ID %d not found", bookID)
	}

	return nil
}
func main() {
	// TODO: Подключение к БД, создание таблиц, тестовые данные, вызовы функций
	fmt.Println("Starting library system...")

	// Подключаемся к БД
	db, err := connectDB()
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	fmt.Println("Successfully connected to database!")

	// Создаем таблицы
	err = createTables(db)
	if err != nil {
		log.Fatal("Failed to create tables:", err)
	}

	// Добавляем автора и запоминаем его ID
	author := Author{
		Name:      "Оскар Уайльд",
		BirthYear: intPtr(1854),          // исправил год рождения
		Country:   stringPtr("Ирландия"), // исправил страну
	}

	authorID, err := addAuthor(db, author)
	if err != nil {
		log.Fatal("Failed to add author:", err)
	}
	fmt.Printf("Added author with ID: %d\n", authorID)

	// Теперь добавляем книгу, используя REAL authorID
	book := Book{
		Title:           "Портрет Дориана Грея",
		AuthorID:        authorID,     // используем реальный ID автора!
		PublicationYear: intPtr(1890), // правильный год издания
		ISBN:            stringPtr("9781234567890"),
		Price:           float64Ptr(5),
	}

	bookID, err := addBook(db, book)
	if err != nil {
		log.Fatal("Failed to add book:", err)
	}
	fmt.Printf("Added book with ID: %d\n", bookID)

	// Ищем книги автора с ID=1 (Лев Толстой)
	books, err := findBooksByAuthor(db, 1)
	if err != nil {
		log.Fatal(err)
	}

	// Выводим найденные книги
	for _, book := range books {
		fmt.Printf("Книга: %s, Год: %d\n", book.Title, *book.PublicationYear)
	}

	// Получаем статистику по годам
	stats, err := countBooksByYear(db)
	if err != nil {
		log.Fatal(err)
	}

	// Выводим красивую статистику
	fmt.Println("Статистика книг по годам:")
	for year, count := range stats {
		fmt.Printf("Год %d: %d книг(и)\n", year, count)
	}
	// Обновляем книгу с ID=1
	updates := map[string]interface{}{
		"title": "Война и мир (новое издание)",
		"price": 999.99,
		"isbn":  "9781234567890",
	}

	err = updateBook(db, 1, updates)
	if err != nil {
		log.Fatal("Ошибка обновления:", err)
	}

	fmt.Println("Книга успешно обновлена!")

	err = deleteBook(db, bookID)
	if err != nil {
		log.Fatal("Failed to delete book:", err)
	}

	fmt.Println("Книга успешно удалена!")

}
