package main

import (
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/gorilla/mux"
	_ "github.com/lib/pq"
)

// Columnas de un Llibre (sin id), en el mismo orden que Book.fields().
const (
	bookColumns = "titol, autor, prestatge, posicio, habitacio, tipus, editorial, idioma, notes"
	bookValues  = "$1, $2, $3, $4, $5, $6, $7, $8, $9"
	selectBooks = "SELECT id, " + bookColumns + " FROM books"
	insertBook  = "INSERT INTO books (" + bookColumns + ") VALUES (" + bookValues + ")"
)

func scanBook(row interface{ Scan(...any) error }) (Book, error) {
	book := Book{}
	err := row.Scan(append([]any{&book.ID}, book.fields()...)...)
	return book, err
}

func main() {
	db, err := sql.Open("postgres", os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()	

	_, err = db.Exec("CREATE TABLE IF NOT EXISTS books (id SERIAL PRIMARY KEY, titol TEXT, autor TEXT, prestatge TEXT, posicio TEXT, habitacio TEXT, tipus TEXT, editorial TEXT, idioma TEXT, notes TEXT)")

	if err != nil {
		log.Fatal(err)
	}
	
	importAndParseDB(db)

	log.Fatal(http.ListenAndServe(":"+os.Getenv("PORT"), newHandler(db)))
}

func newHandler(db *sql.DB) http.Handler {
	router := mux.NewRouter()

	router.HandleFunc("/", returnHelloWorld()).Methods("GET")
	router.HandleFunc("/books/first", getFirstBook(db)).Methods("GET")
 	router.HandleFunc("/books", getBooks(db)).Methods("GET")
	router.HandleFunc("/books", createBook(db)).Methods("POST")
	router.HandleFunc("/books/{id}", deleteBook(db)).Methods("DELETE") 
	router.HandleFunc("/books/{id}", updateBook(db)).Methods("PUT") 
	router.HandleFunc("/login", handleLogin()).Methods("POST")

	return enableCORS(handleMiddleware(router))
}

func enableCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Set CORS headers
		w.Header().Set("Access-Control-Allow-Origin", "*") // Allow any origin
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		// Check if the request is for CORS preflight
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		// Pass down the request to the next middleware (or final handler)
		next.ServeHTTP(w, r)
	})

}


func handleMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if(r.Method != "GET" && r.URL.Path != "/login") {
			token := r.Header.Get("Authorization")
			if token != os.Getenv("TOKEN") {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
		}
		w.Header().Set("Content-Type", "application/json")
		next.ServeHTTP(w, r)
	})
}

func handleLogin() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userData := LoginData{}
		err := json.NewDecoder(r.Body).Decode(&userData)
		if err != nil {
			http.Error(w, http.StatusText(400), 400)
			return
		}
		
		if userData.Email == os.Getenv("EMAIL") && userData.Password == os.Getenv("PASSWORD") {
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(os.Getenv("TOKEN"))
		} else {
			w.WriteHeader(http.StatusUnauthorized)
		}
	}
}

func returnHelloWorld() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, "Hello World")
	}
}

func getFirstBook(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		book, err := scanBook(db.QueryRow(selectBooks + " LIMIT 1"))
		if err != nil {
			http.Error(w, http.StatusText(500), 500)
			return
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(book)
	}
}

func getBooks(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rows, err := db.Query(selectBooks + " ORDER BY id")
		if err != nil {
			http.Error(w, http.StatusText(500), 500)
			return
		}
		defer rows.Close()

		books := make([]Book, 0)
		for rows.Next() {
			book, err := scanBook(rows)
			if err != nil {
				http.Error(w, http.StatusText(500), 500)
				return
			}
			books = append(books, book)
		}
		if err = rows.Err(); err != nil {
			http.Error(w, http.StatusText(500), 500)
			return
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(books)
	}
}

func createBook(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			http.Error(w, http.StatusText(405), 405)
			return
		}
		book := Book{}
		err := json.NewDecoder(r.Body).Decode(&book)
		if err != nil {
			http.Error(w, http.StatusText(400), 400)
			return
		}
		book.trim()

		book, err = scanBook(db.QueryRow(insertBook+" RETURNING id, "+bookColumns, book.fields()...))
		if err != nil {
			http.Error(w, http.StatusText(500), 500)
			return
		}

		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(book)
	}
}

func updateBook(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := mux.Vars(r)["id"]
		book := Book{}
		err := json.NewDecoder(r.Body).Decode(&book)
		if err != nil {
			http.Error(w, http.StatusText(400), 400)
			return
		}
		book.trim()

		book, err = scanBook(db.QueryRow("UPDATE books SET ("+bookColumns+") = ("+bookValues+") WHERE id = $10 RETURNING id, "+bookColumns, append(book.fields(), id)...))
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, http.StatusText(404), 404)
			return
		}
		if err != nil {
			http.Error(w, http.StatusText(500), 500)
			return
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(book)
	}
}

func deleteBook(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {		
		id := mux.Vars(r)["id"]
		res, err := db.Exec("DELETE FROM books WHERE id = $1", id)
		if err != nil {
			http.Error(w, http.StatusText(500), 500)
			return
		}

		if n, err := res.RowsAffected(); err != nil {
			http.Error(w, http.StatusText(500), 500)
			return
		} else if n == 0 {
			http.Error(w, http.StatusText(404), 404)
			return
		}

		w.WriteHeader(http.StatusOK)
	}
}

func importAndParseDB(db *sql.DB) {

	// Check the db is empty
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM books").Scan(&count)
	if err != nil {
		log.Fatal(err)
	}
	if count > 0 {
		return
	}

	// Open the file
	csvfile, err := os.Open("biblioteca.csv")
	if err != nil {
		log.Fatalln("Couldn't open the csv file", err)
	}

	// Parse the file
	r := csv.NewReader(csvfile)
	for {
		// Read each record from csv
		record, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Fatal(err)
		}
		
		//make sure the tipus section starts with capital letter
		record[5] = strings.Title(record[5])
		record[6] = strings.Title(record[6])
		if record[8] != "" {
			record[8] = strings.Title(record[8])
		}
		
		_, dbErr := db.Exec(insertBook, record[0], record[1], record[2], record[3], record[4], record[5], record[6], record[7], record[8])
		if dbErr != nil {
			log.Fatal(dbErr)
		}
	}
}