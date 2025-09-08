package repositories

import (
	"context"
	"github.com/jackc/pgx/v5"
	"library-system/models"
)

type EnrollmentRepository struct {
	conn *pgx.Conn
}

func NewEnrollmentRepository(conn *pgx.Conn) *EnrollmentRepository {
	return &EnrollmentRepository{conn: conn}
}

func (r *EnrollmentRepository) CreateEnrollment(ctx context.Context, enrollment *models.Enrollment) error {
	query := `
        INSERT INTO enrollments (student_id, course_id, grade, paid)
        VALUES ($1, $2, $3, $4)
        RETURNING id, created_at
    `

	return r.conn.QueryRow(ctx, query,
		enrollment.StudentID, enrollment.CourseID, enrollment.Grade, enrollment.Paid,
	).Scan(&enrollment.ID, &enrollment.CreatedAt)
}

func (r *EnrollmentRepository) UpdateGrade(ctx context.Context, enrollmentID int, grade int) error {
	query := `UPDATE enrollments SET grade = $1 WHERE id = $2`
	_, err := r.conn.Exec(ctx, query, grade, enrollmentID)
	return err
}

func (r *EnrollmentRepository) MarkAsPaid(ctx context.Context, enrollmentID int) error {
	query := `UPDATE enrollments SET paid = true WHERE id = $1`
	_, err := r.conn.Exec(ctx, query, enrollmentID)
	return err
}

func (r *EnrollmentRepository) DeleteEnrollment(ctx context.Context, enrollmentID int) error {
	query := `DELETE FROM enrollments WHERE id = $1`
	_, err := r.conn.Exec(ctx, query, enrollmentID)
	return err
}

// Студенты, оплатившие хотя бы один курс
// Для обработки NULL значений используйте sql.NullString или указатели
func (r *EnrollmentRepository) GetStudentsWithPayments(ctx context.Context) ([]models.StudentWithPayments, error) {
	query := `
        SELECT DISTINCT s.id, s.first_name, s.last_name, c.name
        FROM students s
        JOIN enrollments e ON s.id = e.student_id
        JOIN payments p ON e.id = p.enrollment_id
        JOIN courses c ON e.course_id = c.id
        WHERE e.paid = true
        ORDER BY s.last_name, s.first_name
    `

	rows, err := r.conn.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var students []models.StudentWithPayments
	for rows.Next() {
		var student models.StudentWithPayments
		// Добавляем курс в сканирование
		if err := rows.Scan(&student.StudentID, &student.FirstName, &student.LastName, &student.CourseName); err != nil {
			return nil, err
		}
		students = append(students, student)
	}

	return students, nil
}

// Курсы без студентов (LEFT JOIN)
func (r *EnrollmentRepository) GetCoursesWithoutStudents(ctx context.Context) ([]string, error) {
	query := `
        SELECT c.name
        FROM courses c
        LEFT JOIN enrollments e ON c.id = e.course_id
        WHERE e.id IS NULL
    `

	rows, err := r.conn.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var courses []string
	for rows.Next() {
		var course string
		if err := rows.Scan(&course); err != nil {
			return nil, err
		}
		courses = append(courses, course)
	}

	return courses, nil
}

// Сумма оплат по курсам (агрегатная функция)
func (r *EnrollmentRepository) GetTotalPaymentsByCourse(ctx context.Context) (map[string]float64, error) {
	query := `
        SELECT c.name, COALESCE(SUM(p.amount), 0) as total_amount
        FROM courses c
        LEFT JOIN enrollments e ON c.id = e.course_id
        LEFT JOIN payments p ON e.id = p.enrollment_id
        GROUP BY c.name
        ORDER BY total_amount DESC
    `

	rows, err := r.conn.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make(map[string]float64)
	for rows.Next() {
		var course string
		var amount float64
		if err := rows.Scan(&course, &amount); err != nil {
			return nil, err
		}
		result[course] = amount
	}

	return result, nil
}

// Ранжирование студентов по сумме оплат (оконная функция)
func (r *EnrollmentRepository) GetStudentPaymentRanking(ctx context.Context) ([]models.StudentWithPayments, error) {
	query := `
        SELECT 
            s.id,
            s.first_name,
            s.last_name,
            COALESCE(SUM(p.amount), 0) as total_amount,
            RANK() OVER (ORDER BY COALESCE(SUM(p.amount), 0) DESC) as payment_rank
        FROM students s
        LEFT JOIN enrollments e ON s.id = e.student_id
        LEFT JOIN payments p ON e.id = p.enrollment_id
        GROUP BY s.id
        ORDER BY total_amount DESC
    `

	rows, err := r.conn.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var students []models.StudentWithPayments
	for rows.Next() {
		var student models.StudentWithPayments
		var rank int
		if err := rows.Scan(&student.StudentID, &student.FirstName, &student.LastName, &student.TotalAmount, &rank); err != nil {
			return nil, err
		}
		students = append(students, student)
	}

	return students, nil
}
