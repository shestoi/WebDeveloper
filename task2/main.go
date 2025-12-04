package main

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"log"
	"os"
	"time"
)

// TODO: Структуры для студентов, курсов, зачислений, платежей
// Student представляет студента

type Student struct {
	ID        int
	Name      string
	Group     string
	BirthYear int
}

// Course представляет учебный курс
type Course struct {
	ID      int
	Title   string
	Credits int
}

// Enrollment представляет запись о зачислении студента на курс
type Enrollment struct {
	ID        int
	StudentID int
	CourseID  int
	Grade     *int
	Paid      bool
}

// Payment представляет платеж за курс
type Payment struct {
	ID           int
	EnrollmentID int
	Amount       float64
	PaidAt       time.Time
}

func intPtr(i int) *int {
	return &i
}

// TODO: Функция подключения к БД (через pgxpool, с переменными окружения)
func connectDB() (*pgxpool.Pool, error) {
	//godotenv.Load()
	dsn := "postgres://andrey:@localhost:5432/university?sslmode=disable"
	return pgxpool.New(context.Background(), dsn)
}

// TODO: Функция создания таблиц (чтение schema.sql)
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

// TODO: Функция зачисления студента на курс с созданием платежа (транзакция)
// enrollStudentWithPayment зачисляет студента на курс и создает платеж в одной транзакции
func enrollStudentWithPayment(ctx context.Context, db *pgxpool.Pool, studentID, courseID int, amount float64) error {
	tx, err := db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// 1. Зачисление (еще не подтверждено)
	var enrollmentID int
	err = tx.QueryRow(ctx,
		`INSERT INTO enrollments (student_id, course_id, paid) 
         VALUES ($1, $2, false) RETURNING id`, // false - требует подтверждения
		studentID, courseID).Scan(&enrollmentID)
	if err != nil {
		return err
	}

	// 2. Создаем платеж
	_, err = tx.Exec(ctx,
		`INSERT INTO payments (enrollment_id, amount) VALUES ($1, $2)`,
		enrollmentID, amount)
	if err != nil {
		return err
	}

	// 3. НЕ ставим paid = true! Только создали платеж, но не подтвердили
	fmt.Printf("Студент %d зачислен на курс %d, создан платеж %.2f (требует подтверждения)\n",
		studentID, courseID, amount)
	return tx.Commit(ctx)
}

// TODO: Функция обновления оценки и оплаты (транзакция)
func updateGradeAndPayment(ctx context.Context, db *pgxpool.Pool, enrollmentID int, grade int) error {
	tx, err := db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// 1. Обновляем оценку
	result, err := tx.Exec(ctx,
		`UPDATE enrollments SET grade = $1 WHERE id = $2`,
		grade, enrollmentID)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("запись о зачислении с ID %d не найдена", enrollmentID)
	}

	// 2. ПОДТВЕРЖДАЕМ оплату (меняем с false на true)
	result, err = tx.Exec(ctx,
		`UPDATE enrollments SET paid = true WHERE id = $1`,
		enrollmentID)
	if err != nil {
		return err
	}

	fmt.Printf("Оценка %d установлена и оплата ПОДТВЕРЖДЕНА для зачисления %d\n", grade, enrollmentID)
	return tx.Commit(ctx)
}

// TODO: Функция удаления студента и связанных записей (транзакция)
// Эта функция РАБОТАЕТ благодаря CASCADE!
func deleteStudent(ctx context.Context, db *pgxpool.Pool, studentID int) error {
	tx, err := db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	//// Проверяем, существует ли студент
	//    var studentExists bool
	//    err = tx.QueryRow(ctx,
	//        `SELECT EXISTS(SELECT 1 FROM students WHERE id = $1)`,
	//        studentID).Scan(&studentExists)
	//    if err != nil {
	//        return fmt.Errorf("ошибка проверки студента: %w", err)
	//    }
	//
	//    if !studentExists {
	//        return fmt.Errorf("студент с ID %d не найден", studentID)
	//    }

	result, err := tx.Exec(ctx, "DELETE FROM students WHERE id = $1", studentID)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("студент %d не найден", studentID)
	}

	return tx.Commit(ctx)
}

// TODO: Функции для выполнения сложных SQL-запросов
// getStudentsWithPayments возвращает студентов, оплативших хотя бы один курс
func getStudentsWithPayments(ctx context.Context, db *pgxpool.Pool) ([]Student, error) {
	query := `
        SELECT DISTINCT s.id, s.name, s.group, s.birth_year
        FROM students s
        INNER JOIN enrollments e ON s.id = e.student_id
        WHERE e.paid = true
        ORDER BY s.id`

	rows, err := db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("ошибка выполнения запроса: %w", err)
	}
	defer rows.Close()

	var students []Student
	for rows.Next() {
		var s Student
		if err := rows.Scan(&s.ID, &s.Name, &s.Group, &s.BirthYear); err != nil {
			return nil, fmt.Errorf("ошибка сканирования: %w", err)
		}
		students = append(students, s)
	}

	// Проверяем ошибки после итерации
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ошибка при чтении строк: %w", err)
	}

	return students, nil
}

// getCoursesWithoutStudents находит курсы, на которые никто не записан
func getCoursesWithoutStudents(ctx context.Context, db *pgxpool.Pool) ([]Course, error) {
	query := `
        SELECT c.id, c.title, c.credits
        FROM courses c
        LEFT JOIN enrollments e ON c.id = e.course_id
        WHERE e.id IS NULL
        ORDER BY c.id`

	rows, err := db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("ошибка выполнения запроса: %w", err)
	}
	defer rows.Close()

	var courses []Course
	for rows.Next() {
		var c Course
		if err := rows.Scan(&c.ID, &c.Title, &c.Credits); err != nil {
			return nil, fmt.Errorf("ошибка сканирования: %w", err)
		}
		courses = append(courses, c)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ошибка при чтении строк: %w", err)
	}

	return courses, nil
}

// Для каждого курса вывести сумму всех оплат.
type CoursePayment struct {
	CourseID    int
	CourseTitle string
	Credits     int
	TotalAmount float64
}

func getCoursesPaymentSums(ctx context.Context, db *pgxpool.Pool) ([]CoursePayment, error) {
	query := `
	SELECT 
    	c.id, 
    	c.title, 
    	c.credits, 
    	COALESCE(SUM(p.amount), 0) as total_amount
	FROM courses c
	LEFT JOIN enrollments e ON c.id = e.course_id
	LEFT JOIN payments p ON e.id = p.enrollment_id
	GROUP BY c.id, c.title, c.credits
	ORDER BY total_amount DESC;`

	rows, err := db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []CoursePayment

	for rows.Next() {
		var result CoursePayment
		if err := rows.Scan(&result.CourseID, &result.CourseTitle, &result.Credits, &result.TotalAmount); err != nil {
			return nil, err
		}
		results = append(results, result)
	}

	return results, nil
}

// StudentRank представляет студента с его рангом по оплатам
type StudentRank struct {
	ID        int     `db:"id"`
	Name      string  `db:"name"`
	Group     string  `db:"group"`
	TotalPaid float64 `db:"total_paid"`
	Rank      int     `db:"rank"`
}

// getStudentsPaymentRanking возвращает рейтинг студентов по сумме оплат
func getStudentsPaymentRanking(ctx context.Context, db *pgxpool.Pool) ([]StudentRank, error) {
	query := `
        SELECT 
            s.id,
            s.name,
            s.group,
            COALESCE(SUM(p.amount), 0) as total_paid,
            RANK() OVER (ORDER BY COALESCE(SUM(p.amount), 0) DESC) as rank
        FROM students s
        LEFT JOIN enrollments e ON s.id = e.student_id
        LEFT JOIN payments p ON e.id = p.enrollment_id
        GROUP BY s.id, s.name, s.group
        ORDER BY total_paid DESC`

	rows, err := db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("ошибка выполнения запроса: %w", err)
	}
	defer rows.Close()

	var rankings []StudentRank

	for rows.Next() {
		var sr StudentRank
		if err := rows.Scan(&sr.ID, &sr.Name, &sr.Group, &sr.TotalPaid, &sr.Rank); err != nil {
			return nil, fmt.Errorf("ошибка сканирования: %w", err)
		}
		rankings = append(rankings, sr)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ошибка при чтении строк: %w", err)
	}

	return rankings, nil
}
func main() {
	// TODO: Подключение, создание таблиц, тестовые данные, вызовы функций
	fmt.Println("Starting library system...")

	ctx := context.Background()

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

	// Создаем тестовые данные
	fmt.Println("\n--- Создание тестовых данных ---")
	if err := createTestData(ctx, db); err != nil {
		log.Fatal("Failed to create test data:", err)
	}

	// 1. Зачисление студента с платежом
	fmt.Println("\n1. Зачисление студента с платежом:")
	if err := enrollStudentWithPayment(ctx, db, 1, 1, 15000.50); err != nil {
		fmt.Printf("Ошибка: %v\n", err)
	}

	// 2. Обновление оценки и подтверждение оплаты
	fmt.Println("\n2. Обновление оценки и подтверждение оплаты:")
	if err := updateGradeAndPayment(ctx, db, 1, 5); err != nil {
		fmt.Printf("Ошибка: %v\n", err)
	}

	// 3. Зачисление еще одного студента (без подтверждения оплаты)
	fmt.Println("\n3. Зачисление второго студента (платеж требует подтверждения):")
	if err := enrollStudentWithPayment(ctx, db, 2, 2, 12000.00); err != nil {
		fmt.Printf("Ошибка: %v\n", err)
	}

	// 5. Демонстрация удаления (закомментировано для безопасности)
	fmt.Println("\n5. Удаление студента:")
	if err := deleteStudent(ctx, db, 3); err != nil {
		fmt.Printf("❌ Ошибка: %v\n", err)
	} else {
		fmt.Println("Студент удален")
	}

	//Студенты с оплатой хотя бы на одном курсе
	paidStudents, err := getStudentsWithPayments(ctx, db)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Студенты, оплатившие хотя бы один курс:")
	for _, student := range paidStudents {
		fmt.Printf("- %s (Группа: %s)\n", student.Name, student.Group)
	}
	//Курсы на которые никто не зачислен
	emptyCourses, err := getCoursesWithoutStudents(ctx, db)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Курсы без студентов:")
	if len(emptyCourses) == 0 {
		fmt.Println("Все курсы имеют студентов!")
	} else {
		for _, course := range emptyCourses {
			fmt.Printf("- %s (%d кредитов)\n", course.Title, course.Credits)
		}
	}
	//Суммы оплат по курсам
	coursePayments, err := getCoursesPaymentSums(ctx, db)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Суммы оплат по курсам:")
	for _, cp := range coursePayments {
		fmt.Printf("- %s (ID: %d): %.2f руб. (%d кредитов)\n",
			cp.CourseTitle, cp.CourseID, cp.TotalAmount, cp.Credits)
	}
	//Ранг студентов по суммам оплат
	rankings, err := getStudentsPaymentRanking(ctx, db)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Рейтинг студентов по сумме оплат:")
	for _, student := range rankings {
		fmt.Printf("#%d: %s (Группа: %s) - %.2f руб.\n",
			student.Rank, student.Name, student.Group, student.TotalPaid)
	}

}

// createTestData создает тестовые данные
func createTestData(ctx context.Context, db *pgxpool.Pool) error {
	// Очищаем существующие данные
	_, err := db.Exec(ctx, "DELETE FROM payments")
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, "DELETE FROM enrollments")
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, "DELETE FROM students")
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, "DELETE FROM courses")
	if err != nil {
		return err
	}

	// Создаем студентов
	students := []Student{
		{Name: "Иван Иванов", Group: "ГР-1", BirthYear: 2000},
		{Name: "Петр Петров", Group: "ГР-2", BirthYear: 2001},
		{Name: "Мария Сидорова", Group: "ГР-1", BirthYear: 1999},
		{Name: "Алексей Козлов", Group: "ГР-3", BirthYear: 2002},
	}

	for _, student := range students {
		_, err := db.Exec(ctx,
			"INSERT INTO students (name, \"group\", birth_year) VALUES ($1, $2, $3)",
			student.Name, student.Group, student.BirthYear)
		if err != nil {
			return err
		}
	}

	// Создаем курсы
	courses := []Course{
		{Title: "Программирование на Go", Credits: 5},
		{Title: "Базы данных", Credits: 4},
		{Title: "Алгоритмы", Credits: 6},
		{Title: "Математический анализ", Credits: 5},
	}

	for _, course := range courses {
		_, err := db.Exec(ctx,
			"INSERT INTO courses (title, credits) VALUES ($1, $2)",
			course.Title, course.Credits)
		if err != nil {
			return err
		}
	}

	fmt.Println("Тестовые данные созданы:")
	fmt.Println("  - 4 студента")
	fmt.Println("  - 4 курса")
	return nil
}
