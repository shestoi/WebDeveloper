package services

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5"
	"time"
)

type StudentService struct {
	db *pgx.Conn
}

func NewStudentService(db *pgx.Conn) *StudentService {
	return &StudentService{db: db}
}

// 1. Зачисление на курс с созданием платежа (транзакция)
func (s *StudentService) EnrollStudentWithPayment(ctx context.Context, studentID, courseID int, amount float64) error {
	tx, err := s.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %v", err)
	}
	defer tx.Rollback(ctx)

	// УДАЛЕНО: enrollmentRepo := repositories.NewEnrollmentRepository(s.db)
	// УДАЛЕНО: paymentRepo := repositories.NewPaymentRepository(s.db)

	// Создаем зачисление
	var enrollmentID int
	var createdAt time.Time

	query := `
        INSERT INTO enrollments (student_id, course_id, paid)
        VALUES ($1, $2, $3)
        RETURNING id, created_at
    `

	err = tx.QueryRow(ctx, query, studentID, courseID, true).
		Scan(&enrollmentID, &createdAt)
	if err != nil {
		return fmt.Errorf("failed to create enrollment: %v", err)
	}

	// Создаем платеж
	var paymentID int
	var paidAt time.Time

	paymentQuery := `
        INSERT INTO payments (enrollment_id, amount)
        VALUES ($1, $2)
        RETURNING id, paid_at
    `

	err = tx.QueryRow(ctx, paymentQuery, enrollmentID, amount).
		Scan(&paymentID, &paidAt)
	if err != nil {
		return fmt.Errorf("failed to create payment: %v", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %v", err)
	}

	fmt.Printf("Student %d enrolled to course %d with payment %.2f (Enrollment ID: %d)\n",
		studentID, courseID, amount, enrollmentID)
	return nil
}

// 2. Обновление оценки и отметка оплаты (транзакция)
func (s *StudentService) UpdateGradeAndMarkPaid(ctx context.Context, enrollmentID, grade int) error {
	tx, err := s.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, "UPDATE enrollments SET grade = $1 WHERE id = $2", grade, enrollmentID)
	if err != nil {
		return fmt.Errorf("failed to update grade: %v", err)
	}

	_, err = tx.Exec(ctx, "UPDATE enrollments SET paid = true WHERE id = $1", enrollmentID)
	if err != nil {
		return fmt.Errorf("failed to mark as paid: %v", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %v", err)
	}

	fmt.Printf("Enrollment %d updated with grade %d and marked as paid\n", enrollmentID, grade)
	return nil
}

// 3. Удаление студента со всеми связанными записями (транзакция)
func (s *StudentService) DeleteStudentWithData(ctx context.Context, studentID int) error {
	tx, err := s.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, `
        DELETE FROM payments 
        WHERE enrollment_id IN (SELECT id FROM enrollments WHERE student_id = $1)
    `, studentID)
	if err != nil {
		return fmt.Errorf("failed to delete payments: %v", err)
	}

	_, err = tx.Exec(ctx, "DELETE FROM enrollments WHERE student_id = $1", studentID)
	if err != nil {
		return fmt.Errorf("failed to delete enrollments: %v", err)
	}

	_, err = tx.Exec(ctx, "DELETE FROM students WHERE id = $1", studentID)
	if err != nil {
		return fmt.Errorf("failed to delete student: %v", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %v", err)
	}

	fmt.Printf("Student %d and all related data deleted successfully\n", studentID)
	return nil
}
