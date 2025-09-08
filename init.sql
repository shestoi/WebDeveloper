-- Создание таблиц
CREATE TABLE IF NOT EXISTS authors (
                                       id SERIAL PRIMARY KEY,
                                       name VARCHAR(100) NOT NULL,
    birth_date DATE,
    country VARCHAR(50)
    );

CREATE TABLE IF NOT EXISTS books (
                                     id SERIAL PRIMARY KEY,
                                     title VARCHAR(200) NOT NULL,
    author_id INTEGER REFERENCES authors(id),
    isbn VARCHAR(20) UNIQUE,
    publication_year INTEGER,
    genre VARCHAR(50),
    available BOOLEAN DEFAULT TRUE
    );

CREATE TABLE IF NOT EXISTS readers (
                                       id SERIAL PRIMARY KEY,
                                       first_name VARCHAR(50) NOT NULL,
    last_name VARCHAR(50) NOT NULL,
    email VARCHAR(100) UNIQUE,
    phone VARCHAR(20)
    );

CREATE TABLE IF NOT EXISTS book_loans (
                                          id SERIAL PRIMARY KEY,
                                          book_id INTEGER REFERENCES books(id),
    reader_id INTEGER REFERENCES readers(id),
    loan_date DATE NOT NULL DEFAULT CURRENT_DATE,
    return_date DATE,
    returned BOOLEAN DEFAULT FALSE
    );

-- Тестовые данные
INSERT INTO authors (name, birth_date, country) VALUES
                                                    ('Лев Толстой', '1828-09-09', 'Россия'),
                                                    ('Фёдор Достоевский', '1821-11-11', 'Россия'),
                                                    ('Антон Чехов', '1860-01-29', 'Россия')
    ON CONFLICT DO NOTHING;

INSERT INTO books (title, author_id, isbn, publication_year, genre, available) VALUES
                                                                                   ('Война и мир', 1, '978-5-389-07464-4', 1869, 'Роман', true),
                                                                                   ('Анна Каренина', 1, '978-5-389-07465-1', 1877, 'Роман', true),
                                                                                   ('Преступление и наказание', 2, '978-5-699-40445-2', 1866, 'Роман', true),
                                                                                   ('Идиот', 2, '978-5-699-40446-9', 1869, 'Роман', false),
                                                                                   ('Вишневый сад', 3, '978-5-699-40447-6', 1904, 'Пьеса', true)
    ON CONFLICT DO NOTHING;
-- Таблицы для образовательной системы
CREATE TABLE IF NOT EXISTS students (
                                        id SERIAL PRIMARY KEY,
                                        first_name VARCHAR(50) NOT NULL,
    last_name VARCHAR(50) NOT NULL,
    email VARCHAR(100) UNIQUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
    );

CREATE TABLE IF NOT EXISTS courses (
                                       id SERIAL PRIMARY KEY,
                                       name VARCHAR(100) NOT NULL,
    description TEXT,
    price DECIMAL(10, 2) DEFAULT 0
    );

CREATE TABLE IF NOT EXISTS enrollments (
                                           id SERIAL PRIMARY KEY,
                                           student_id INTEGER REFERENCES students(id),
    course_id INTEGER REFERENCES courses(id),
    grade INTEGER,
    paid BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
    );

CREATE TABLE IF NOT EXISTS payments (
                                        id SERIAL PRIMARY KEY,
                                        enrollment_id INTEGER REFERENCES enrollments(id),
    amount DECIMAL(10, 2) NOT NULL,
    paid_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
    );

-- Вставляем тестовые данные
INSERT INTO students (first_name, last_name, email) VALUES
                                                        ('Иван', 'Иванов', 'ivan@mail.ru'),
                                                        ('Петр', 'Петров', 'petr@mail.ru'),
                                                        ('Мария', 'Сидорова', 'maria@mail.ru');

INSERT INTO courses (name, description, price) VALUES
                                                   ('Программирование на Go', 'Изучение языка Go', 5000.00),
                                                   ('Базы данных', 'Работа с PostgreSQL', 6000.00),
                                                   ('Веб-разработка', 'Создание веб-приложений', 7500.00);

INSERT INTO enrollments (student_id, course_id, grade, paid) VALUES
                                                                 (1, 1, 85, TRUE),
                                                                 (1, 2, 90, FALSE),
                                                                 (2, 1, 78, TRUE),
                                                                 (3, 3, 92, TRUE);

INSERT INTO payments (enrollment_id, amount) VALUES
                                                 (1, 5000.00),
                                                 (3, 5000.00),
                                                 (4, 7500.00);