-- Удаляем существующие таблицы (для чистоты при тестировании)
DROP TABLE IF EXISTS payments;
DROP TABLE IF EXISTS enrollments;
DROP TABLE IF EXISTS students;
DROP TABLE IF EXISTS courses;

-- Создаем таблицу студентов
CREATE TABLE students (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    "group" VARCHAR(20) NOT NULL,
    birth_year INTEGER
);

-- Создаем таблицу курсов
CREATE TABLE courses (
    id SERIAL PRIMARY KEY,
    title VARCHAR(100) NOT NULL,
    credits INTEGER
);

-- Создаем таблицу зачислений (расширенная версия)
CREATE TABLE enrollments (
    id SERIAL PRIMARY KEY,
    student_id INTEGER REFERENCES students(id) ON DELETE CASCADE,
    course_id INTEGER REFERENCES courses(id) ON DELETE CASCADE,
    grade INTEGER CHECK (grade BETWEEN 1 AND 5),
    paid BOOLEAN DEFAULT FALSE,
    UNIQUE(student_id, course_id) -- Один студент не может быть записан на курс дважды
);

-- Создаем таблицу платежей (новая таблица)
CREATE TABLE payments (
    id SERIAL PRIMARY KEY,
    enrollment_id INTEGER REFERENCES enrollments(id) ON DELETE CASCADE,
    amount NUMERIC(10,2) NOT NULL CHECK (amount > 0),
    paid_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Создаем индексы для ускорения запросов
CREATE INDEX idx_students_group ON students("group");
CREATE INDEX idx_enrollments_grade ON enrollments(grade);
CREATE INDEX idx_enrollments_student_course ON enrollments(student_id, course_id);
CREATE INDEX idx_payments_enrollment_id ON payments(enrollment_id);
