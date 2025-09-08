package models

import "time"

// Student - студент
type Student struct {
	ID        int       `json:"id"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

// Course - курс
type Course struct {
	ID          int     `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
}

type Author struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	BirthDate time.Time `json:"birth_date"`
	Country   string    `json:"country"`
}

type Book struct {
	ID              int    `json:"id"`
	Title           string `json:"title"`
	AuthorID        int    `json:"author_id"`
	AuthorName      string `json:"author_name"`
	ISBN            string `json:"isbn"`
	PublicationYear int    `json:"publication_year"`
	Genre           string `json:"genre"`
	Available       bool   `json:"available"`
}

type Reader struct {
	ID        int    `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
	Phone     string `json:"phone"`
}

type BookLoan struct {
	ID         int       `json:"id"`
	BookID     int       `json:"book_id"`
	ReaderID   int       `json:"reader_id"`
	LoanDate   time.Time `json:"loan_date"`
	ReturnDate time.Time `json:"return_date"`
	Returned   bool      `json:"returned"`
}

// Enrollment - зачисление на курс
type Enrollment struct {
	ID        int       `json:"id"`
	StudentID int       `json:"student_id"`
	CourseID  int       `json:"course_id"`
	Grade     *int      `json:"grade"` // может быть NULL
	Paid      bool      `json:"paid"`
	CreatedAt time.Time `json:"created_at"`
}

// Payment - платеж
type Payment struct {
	ID           int       `json:"id"`
	EnrollmentID int       `json:"enrollment_id"`
	Amount       float64   `json:"amount"`
	PaidAt       time.Time `json:"paid_at"`
}

// StudentWithPayments - студент с информацией о платежах
type StudentWithPayments struct {
	StudentID   int     `json:"student_id"`
	FirstName   string  `json:"first_name"`
	LastName    string  `json:"last_name"`
	TotalAmount float64 `json:"total_amount"`
	CourseName  string  `json:"course_name"`
}
