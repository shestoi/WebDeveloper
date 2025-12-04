package main

// Book представляет структуру книги в нашей системе
type Book struct {
	ID              int     `json:"id"`
	Title           string  `json:"title"`
	AuthorID        int     `json:"author_id"`
	AuthorName      string  `json:"author_name,omitempty"` // omitempty - поле будет пропущено, если пустое
	PublicationYear int     `json:"publication_year,omitempty"`
	ISBN            string  `json:"isbn,omitempty"`
	Price           float64 `json:"price,omitempty"`
}

// Author представляет структуру автора
type Author struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// CreateBookRequest представляет данные для создания новой книги
type CreateBookRequest struct {
	Title           string  `json:"title"`
	AuthorID        int     `json:"author_id"`
	PublicationYear int     `json:"publication_year,omitempty"`
	ISBN            string  `json:"isbn,omitempty"`
	Price           float64 `json:"price,omitempty"`
}

// ErrorResponse представляет стандартный ответ об ошибке
type ErrorResponse struct {
	Error string `json:"error"`
}

// SuccessResponse представляет стандартный успешный ответ
type SuccessResponse struct {
	Message string `json:"message"`
}
