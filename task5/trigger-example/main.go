package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5"
)

// Структуры для хранения данных
type Course struct {
	ID    int
	Title string
}

type Enrollment struct {
	ID        int
	StudentID int
	CourseID  int
	Grade     float64
}

type CourseAvgGrade struct {
	CourseID int
	AvgGrade float64
}

func main() {
	// Подключение к базе данных
	conn, err := pgx.Connect(context.Background(), "postgres://localhost:5432/student_grades")
	if err != nil {
		log.Fatal("Ошибка подключения к базе данных:", err)
	}
	defer conn.Close(context.Background())

	fmt.Println("✅ Успешно подключились к базе данных")

	// Очистка таблиц перед началом (для чистого теста)
	cleanTables(conn)

	// Добавляем тестовые курсы
	courseIDs := insertTestCourses(conn)

	// Демонстрация работы триггера
	demoTriggerWork(conn, courseIDs)
}

func cleanTables(conn *pgx.Conn) {
	_, err := conn.Exec(context.Background(), "DELETE FROM enrollments")
	if err != nil {
		log.Fatal("Ошибка очистки enrollments:", err)
	}

	_, err = conn.Exec(context.Background(), "DELETE FROM course_avg_grade")
	if err != nil {
		log.Fatal("Ошибка очистки course_avg_grade:", err)
	}

	_, err = conn.Exec(context.Background(), "DELETE FROM courses")
	if err != nil {
		log.Fatal("Ошибка очистки courses:", err)
	}

	// ✅ СБРАСЫВАЕМ SEQUENCE НА 1
	_, err = conn.Exec(context.Background(), "ALTER SEQUENCE courses_id_seq RESTART WITH 1")
	if err != nil {
		log.Fatal("Ошибка сброса sequence:", err)
	}

	_, err = conn.Exec(context.Background(), "ALTER SEQUENCE enrollments_id_seq RESTART WITH 1")
	if err != nil {
		log.Fatal("Ошибка сброса sequence:", err)
	}

	fmt.Println("🧹 Таблицы очищены, sequences сброшены")

	fmt.Println("🧹 Таблицы очищены")
}

//func cleanTables(conn *pgx.Conn) {
//	// TRUNCATE автоматически сбрасывает sequences
//	_, err := conn.Exec(context.Background(), "TRUNCATE TABLE courses, enrollments, course_avg_grade RESTART IDENTITY CASCADE")
//	if err != nil {
//		log.Fatal("Ошибка очистки таблиц:", err)
//	}
//	fmt.Println("🧹 Таблицы очищены (TRUNCATE)")
//}
//Разница между DELETE и TRUNCATE:
//
//DELETE - удаляет данные, но НЕ сбрасывает sequence
//TRUNCATE - удаляет данные И сбрасывает sequence на начальное значение

func insertTestCourses(conn *pgx.Conn) []int {

	courses := []string{
		"Go Programming",
		"Database Design",
		"Web Development",
	}

	var courseIDs []int

	for _, title := range courses {
		var id int
		err := conn.QueryRow(
			context.Background(),
			"INSERT INTO courses (title) VALUES ($1) RETURNING id",
			title,
		).Scan(&id)
		if err != nil {
			log.Fatal("Ошибка вставки курса:", err)
		}
		courseIDs = append(courseIDs, id)
	}

	fmt.Printf("✅ Тестовые курсы добавлены с ID: %v\n", courseIDs)
	return courseIDs
}

func demoTriggerWork(conn *pgx.Conn, courseIDs []int) {
	fmt.Println("\n🎬 Начинаем демонстрацию работы триггера...")

	// Тест 1: Добавляем первую оценку
	fmt.Printf("\n1. Добавляем первую оценку (student 1, course %d, grade 4.5):\n", courseIDs[0])
	insertEnrollment(conn, 1, courseIDs[0], 4.5)
	showAvgGrades(conn)
	time.Sleep(1 * time.Second)

	// Тест 2: Добавляем вторую оценку
	fmt.Printf("\n2. Добавляем вторую оценку (student 2, course %d, grade 3.5):\n", courseIDs[0])
	insertEnrollment(conn, 2, courseIDs[0], 3.5)
	showAvgGrades(conn)
	time.Sleep(1 * time.Second)

	// Тест 3: Обновляем оценку
	fmt.Printf("\n3. Обновляем оценку студента 2 на 5.0 (course %d):\n", courseIDs[0])
	updateEnrollment(conn, 2, courseIDs[0], 5.0)
	showAvgGrades(conn)
	time.Sleep(1 * time.Second)

	// Тест 4: Добавляем оценку для другого курса
	if len(courseIDs) > 1 {
		fmt.Printf("\n4. Добавляем оценку для курса %d (student 1, grade 4.0):\n", courseIDs[1])
		insertEnrollment(conn, 1, courseIDs[1], 4.0)
		showAvgGrades(conn)
		time.Sleep(1 * time.Second)
	}

	// Тест 5: Удаляем оценку
	fmt.Printf("\n5. Удаляем оценку студента 1 с курса %d:\n", courseIDs[0])
	deleteEnrollment(conn, 1, courseIDs[0])
	showAvgGrades(conn)

	fmt.Println("\n🎉 Демонстрация завершена!")
}

func insertEnrollment(conn *pgx.Conn, studentID, courseID int, grade float64) {
	_, err := conn.Exec(
		context.Background(),
		"INSERT INTO enrollments (student_id, course_id, grade) VALUES ($1, $2, $3)",
		studentID, courseID, grade,
	)
	if err != nil {
		log.Fatal("Ошибка вставки записи:", err)
	}
	fmt.Printf("   ✅ Добавлена оценка: студent %d, курс %d, оценка %.1f\n", studentID, courseID, grade)
}

func updateEnrollment(conn *pgx.Conn, studentID, courseID int, newGrade float64) {
	_, err := conn.Exec(
		context.Background(),
		"UPDATE enrollments SET grade = $1 WHERE student_id = $2 AND course_id = $3",
		newGrade, studentID, courseID,
	)
	if err != nil {
		log.Fatal("Ошибка обновления записи:", err)
	}
	fmt.Printf("   ✅ Обновлена оценка: студент %d, курс %d, новая оценка %.1f\n", studentID, courseID, newGrade)
}

func deleteEnrollment(conn *pgx.Conn, studentID, courseID int) {
	_, err := conn.Exec(
		context.Background(),
		"DELETE FROM enrollments WHERE student_id = $1 AND course_id = $2",
		studentID, courseID,
	)
	if err != nil {
		log.Fatal("Ошибка удаления записи:", err)
	}
	fmt.Printf("   ✅ Удалена оценка: студент %d, курс %d\n", studentID, courseID)
}

func showAvgGrades(conn *pgx.Conn) {
	rows, err := conn.Query(context.Background(),
		"SELECT cg.course_id, c.title, cg.avg_grade FROM course_avg_grade cg JOIN courses c ON cg.course_id = c.id")
	if err != nil {
		log.Fatal("Ошибка запроса средних оценок:", err)
	}
	defer rows.Close()

	fmt.Println("   📊 Текущие средние баллы по курсам:")
	fmt.Println("   ┌─────────┬──────────────────┬───────────┐")
	fmt.Println("   │ Course  │ Title            │ Avg Grade │")
	fmt.Println("   ├─────────┼──────────────────┼───────────┤")

	for rows.Next() {
		var courseID int
		var title string
		var avgGrade float64
		err := rows.Scan(&courseID, &title, &avgGrade)
		if err != nil {
			log.Fatal("Ошибка чтения строки:", err)
		}
		fmt.Printf("   │ %7d │ %-16s │ %9.2f │\n", courseID, title, avgGrade)
	}

	fmt.Println("   └─────────┴──────────────────┴───────────┘")
}

//В терминале через psql или в pgAdmin4 через QueryTool
// 1) Создаем нашу базу данных:
//	   CREATE DATABASE student_grades
// 2) Создаем таблицы:
//	   -- Таблица курсов
//	  CREATE TABLE courses (
//    id SERIAL PRIMARY KEY,
//    title VARCHAR(100) NOT NULL
//);
//
//	   -- Таблица записей на курсы с оценками
//	  CREATE TABLE enrollments (
//    id SERIAL PRIMARY KEY,
//    student_id INTEGER NOT NULL,
//    course_id INTEGER NOT NULL,
//    grade NUMERIC(3,1) CHECK (grade >= 1 AND grade <= 5),
//    FOREIGN KEY (course_id) REFERENCES courses(id)
//);
//
//	   -- Таблица для хранения средних баллов по курсам
//	  CREATE TABLE course_avg_grade (
//    course_id INTEGER PRIMARY KEY,
//    avg_grade NUMERIC(3,2),
//    FOREIGN KEY (course_id) REFERENCES courses(id)
//);
// 3) Создаем функцию для триггера:
//	  CREATE OR REPLACE FUNCTION update_course_avg_grade()
//	  RETURNS TRIGGER AS $$
//	  BEGIN
//    -- Обработка случая, когда запись удаляется
//    IF (TG_OP = 'DELETE') THEN
//        -- Пересчитываем средний балл для курса, из которого удалили запись
//        UPDATE course_avg_grade
//        SET avg_grade = (
//            SELECT COALESCE(AVG(grade), 0)
//            FROM enrollments
//            WHERE course_id = OLD.course_id
//        )
//        WHERE course_id = OLD.course_id;
//
//        -- Если в курсе не осталось оценок, удаляем запись из course_avg_grade
//        DELETE FROM course_avg_grade
//        WHERE course_id = OLD.course_id
//        AND NOT EXISTS (SELECT 1 FROM enrollments WHERE course_id = OLD.course_id);
//
//        RETURN OLD;
//
//    -- Обработка случая, когда запись добавляется или обновляется
//    ELSIF (TG_OP = 'INSERT' OR TG_OP = 'UPDATE') THEN
//        -- Вставляем или обновляем средний балл для курса
//        INSERT INTO course_avg_grade (course_id, avg_grade)
//        VALUES (
//            NEW.course_id,
//            (SELECT AVG(grade) FROM enrollments WHERE course_id = NEW.course_id)
//        )
//        ON CONFLICT (course_id)
//        DO UPDATE SET avg_grade = EXCLUDED.avg_grade;
//
//        RETURN NEW;
//    END IF;
//
//    RETURN NULL;
//END;
//$$ LANGUAGE plpgsql;

// 4) Создаем триггер:
//	  CREATE TRIGGER enrollments_grade_change
//	  AFTER INSERT OR UPDATE OR DELETE ON enrollments
//	  FOR EACH ROW EXECUTE FUNCTION update_course_avg_grade();
//	  CREATE TRIGGER
