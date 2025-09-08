package repositories

import (
	"context"
	"library-system/models"

	"github.com/jackc/pgx/v5"
)

type BookRepository struct {
	conn *pgx.Conn
}

func NewBookRepository(conn *pgx.Conn) *BookRepository {
	return &BookRepository{conn: conn}
}

// CreateBook - добавление новой книги
func (r *BookRepository) CreateBook(book *models.Book) error {
	query := `
        INSERT INTO books (title, author_id, isbn, publication_year, genre, available)
        VALUES ($1, $2, $3, $4, $5, $6)
        RETURNING id
    `

	err := r.conn.QueryRow(context.Background(), query,
		book.Title, book.AuthorID, book.ISBN, book.PublicationYear, book.Genre, book.Available).Scan(&book.ID)

	return err
}

// GetBookByID - поиск книги по ID
func (r *BookRepository) GetBookByID(id int) (*models.Book, error) {
	query := `
        SELECT b.id, b.title, b.author_id, a.name, b.isbn, 
               b.publication_year, b.genre, b.available
        FROM books b
        LEFT JOIN authors a ON b.author_id = a.id
        WHERE b.id = $1
    `

	var book models.Book
	err := r.conn.QueryRow(context.Background(), query, id).Scan(
		&book.ID, &book.Title, &book.AuthorID, &book.AuthorName,
		&book.ISBN, &book.PublicationYear, &book.Genre, &book.Available)

	if err != nil {
		return nil, err
	}

	return &book, nil
}

// UpdateBook - обновление информации о книге
func (r *BookRepository) UpdateBook(book *models.Book) error {
	query := `
        UPDATE books 
        SET title = $1, author_id = $2, isbn = $3, 
            publication_year = $4, genre = $5, available = $6
        WHERE id = $7
    `

	_, err := r.conn.Exec(context.Background(), query,
		book.Title, book.AuthorID, book.ISBN, book.PublicationYear,
		book.Genre, book.Available, book.ID)

	return err
}

// DeleteBook - удаление книги
func (r *BookRepository) DeleteBook(id int) error {
	query := "DELETE FROM books WHERE id = $1"
	_, err := r.conn.Exec(context.Background(), query, id)
	return err
}

// GetAllBooks - получение всех книг
func (r *BookRepository) GetAllBooks() ([]models.Book, error) {
	query := `
        SELECT b.id, b.title, b.author_id, a.name, b.isbn, 
               b.publication_year, b.genre, b.available
        FROM books b
        LEFT JOIN authors a ON b.author_id = a.id
        ORDER BY b.title
    `

	rows, err := r.conn.Query(context.Background(), query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var books []models.Book
	for rows.Next() {
		var book models.Book
		err := rows.Scan(&book.ID, &book.Title, &book.AuthorID, &book.AuthorName,
			&book.ISBN, &book.PublicationYear, &book.Genre, &book.Available)
		if err != nil {
			return nil, err
		}
		books = append(books, book)
	}

	return books, nil
}

// SearchBooks - поиск книг по названию или автору
func (r *BookRepository) SearchBooks(query string) ([]models.Book, error) {
	sql := `
        SELECT b.id, b.title, b.author_id, a.name, b.isbn, 
               b.publication_year, b.genre, b.available
        FROM books b
        LEFT JOIN authors a ON b.author_id = a.id
        WHERE b.title ILIKE $1 OR a.name ILIKE $1
        ORDER BY b.title
    `

	searchPattern := "%" + query + "%"
	rows, err := r.conn.Query(context.Background(), sql, searchPattern)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var books []models.Book
	for rows.Next() {
		var book models.Book
		err := rows.Scan(&book.ID, &book.Title, &book.AuthorID, &book.AuthorName,
			&book.ISBN, &book.PublicationYear, &book.Genre, &book.Available)
		if err != nil {
			return nil, err
		}
		books = append(books, book)
	}

	return books, nil
}

// BookExists проверяет, существует ли книга с таким ISBN
func (r *BookRepository) BookExists(isbn string) (bool, error) {
	query := "SELECT COUNT(*) FROM books WHERE isbn = $1"

	var count int
	err := r.conn.QueryRow(context.Background(), query, isbn).Scan(&count)
	if err != nil {
		return false, err
	}

	return count > 0, nil
}
