package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"library-system/database"
	"library-system/repositories"
	"library-system/services"
)

func main() {
	// Подключение к БД
	connString := "postgres://library_user:library_password@localhost:5432/library_db"

	if err := database.InitDB(connString); err != nil {
		log.Fatal("Error connecting to database:", err)
	}
	defer database.CloseDB()

	ctx := context.Background()
	conn, err := database.DB.Acquire(ctx)
	if err != nil {
		log.Fatal("Error acquiring connection:", err)
	}
	defer conn.Release()

	// Создаем сервисы
	studentService := services.NewStudentService(conn.Conn())
	enrollmentRepo := repositories.NewEnrollmentRepository(conn.Conn())

	fmt.Println("=== ТРАНЗАКЦИИ И СЛОЖНЫЕ ЗАПРОСЫ ===")

	// 1. Транзакция: зачисление с платежом
	if err := studentService.EnrollStudentWithPayment(ctx, 2, 2, 6000.00); err != nil {
		log.Printf("Transaction failed: %v", err)
	}

	// 2. Транзакция: обновление оценки и оплаты
	if err := studentService.UpdateGradeAndMarkPaid(ctx, 2, 88); err != nil {
		log.Printf("Transaction failed: %v", err)
	}

	// 3. Сложные запросы
	fmt.Println("\n=== СЛОЖНЫЕ SQL ЗАПРОСЫ ===")

	// Студенты с оплатами
	studentsWithPayments, err := enrollmentRepo.GetStudentsWithPayments(ctx)
	if err != nil {
		log.Printf("Error getting students with payments: %v", err)
	} else {
		fmt.Println("Студенты с оплатами:")
		for _, student := range studentsWithPayments {
			fmt.Printf("- %s %s\n", student.FirstName, student.LastName)
		}
	}

	// Курсы без студентов
	emptyCourses, err := enrollmentRepo.GetCoursesWithoutStudents(ctx)
	if err != nil {
		log.Printf("Error getting empty courses: %v", err)
	} else {
		fmt.Println("\nКурсы без студентов:")
		for _, course := range emptyCourses {
			fmt.Printf("- %s\n", course)
		}
	}

	// Сумма оплат по курсам
	paymentsByCourse, err := enrollmentRepo.GetTotalPaymentsByCourse(ctx)
	if err != nil {
		log.Printf("Error getting payments by course: %v", err)
	} else {
		fmt.Println("\nСумма оплат по курсам:")
		for course, amount := range paymentsByCourse {
			fmt.Printf("- %s: %.2f руб.\n", course, amount)
		}
	}

	// Ранжирование студентов
	ranking, err := enrollmentRepo.GetStudentPaymentRanking(ctx)
	if err != nil {
		log.Printf("Error getting student ranking: %v", err)
	} else {
		fmt.Println("\nРейтинг студентов по оплатам:")
		for i, student := range ranking {
			fmt.Printf("%d. %s %s: %.2f руб.\n", i+1, student.FirstName, student.LastName, student.TotalAmount)
		}
	}

	// 4. Демонстрация контекста с timeout
	fmt.Println("\n=== РАБОТА С КОНТЕКСТОМ ===")

	ctxWithTimeout, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	// Запрос с ограничением по времени
	_, err = enrollmentRepo.GetStudentsWithPayments(ctxWithTimeout)
	if err != nil {
		if err == context.DeadlineExceeded {
			fmt.Println("Запрос отменен по таймауту")
		} else {
			log.Printf("Ошибка запроса: %v", err)
		}
	} else {
		fmt.Println("Запрос выполнен успешно")
	}
}
