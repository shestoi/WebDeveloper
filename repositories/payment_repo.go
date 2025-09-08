package repositories

import (
	"context"
	"github.com/jackc/pgx/v5"
	"library-system/models"
)

type PaymentRepository struct {
	conn *pgx.Conn
}

func NewPaymentRepository(conn *pgx.Conn) *PaymentRepository {
	return &PaymentRepository{conn: conn}
}

func (r *PaymentRepository) CreatePayment(ctx context.Context, payment *models.Payment) error {
	query := `
        INSERT INTO payments (enrollment_id, amount)
        VALUES ($1, $2)
        RETURNING id, paid_at
    `

	return r.conn.QueryRow(ctx, query,
		payment.EnrollmentID, payment.Amount,
	).Scan(&payment.ID, &payment.PaidAt)
}

func (r *PaymentRepository) GetPaymentsByStudent(ctx context.Context, studentID int) ([]models.Payment, error) {
	query := `
        SELECT p.id, p.enrollment_id, p.amount, p.paid_at
        FROM payments p
        JOIN enrollments e ON p.enrollment_id = e.id
        WHERE e.student_id = $1
    `

	rows, err := r.conn.Query(ctx, query, studentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var payments []models.Payment
	for rows.Next() {
		var payment models.Payment
		if err := rows.Scan(&payment.ID, &payment.EnrollmentID, &payment.Amount, &payment.PaidAt); err != nil {
			return nil, err
		}
		payments = append(payments, payment)
	}

	return payments, nil
}
