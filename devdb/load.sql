\set ON_ERROR_STOP on
-- la copia JSON más reciente de backups/ (salida de GET /books)
\set books `cat "$(ls /backups/books-*.json | tail -n 1)"`
CREATE TABLE books (id SERIAL PRIMARY KEY, titol TEXT, autor TEXT, prestatge TEXT, posicio TEXT, habitacio TEXT, tipus TEXT, editorial TEXT, idioma TEXT, notes TEXT);
INSERT INTO books SELECT * FROM json_populate_recordset(NULL::books, :'books');
SELECT setval('books_id_seq', (SELECT MAX(id) FROM books));
