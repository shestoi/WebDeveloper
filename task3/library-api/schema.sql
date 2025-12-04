--DROP TABLE IF EXISTS authors;
--DROP TABLE IF EXISTS books;


CREATE TABLE IF NOT EXISTS authors (
                         id SERIAL PRIMARY KEY,
                         name VARCHAR(100) NOT NULL
);

CREATE TABLE IF NOT EXISTS books (
                       id SERIAL PRIMARY KEY,
                       title VARCHAR(200) NOT NULL,
                       author_id INTEGER REFERENCES authors(id) ON DELETE CASCADE,
                       publication_year INTEGER,
                       isbn VARCHAR(13),
                       price DECIMAL(10,2)
);
