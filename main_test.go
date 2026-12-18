package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
)

// Nunca usa DATABASE_URL: los tests escriben y borran, y no deben tocar producción.
const localDB = "postgres://postgres@127.0.0.1:5433/books?sslmode=disable"

const testToken = "test-token"

func newAPI(t *testing.T) http.Handler {
	t.Helper()
	db, err := sql.Open("postgres", localDB)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := db.Ping(); err != nil {
		t.Fatalf("sin Postgres local (docker compose -f compose.dev.yml up -d --wait): %v", err)
	}
	t.Setenv("TOKEN", testToken)
	return newHandler(db)
}

func call(api http.Handler, method, path string, body any) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if body != nil {
		json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Authorization", testToken)
	res := httptest.NewRecorder()
	api.ServeHTTP(res, req)
	return res
}

func decode[T any](t *testing.T, res *httptest.ResponseRecorder) (v T) {
	t.Helper()
	if err := json.NewDecoder(res.Body).Decode(&v); err != nil {
		t.Fatalf("status %d, respuesta no es JSON: %v", res.Code, err)
	}
	return v
}

func path(id int) string { return "/books/" + strconv.Itoa(id) }

// create crea un Llibre y lo borra al acabar el test.
func create(t *testing.T, api http.Handler, book Book) Book {
	t.Helper()
	res := call(api, "POST", "/books", book)
	if res.Code != http.StatusCreated {
		t.Fatalf("POST /books = %d, quiero 201", res.Code)
	}
	saved := decode[Book](t, res)
	t.Cleanup(func() { call(api, "DELETE", path(saved.ID), nil) })
	return saved
}

func list(t *testing.T, api http.Handler) []Book {
	t.Helper()
	return decode[[]Book](t, call(api, "GET", "/books", nil))
}

func find(books []Book, id int) (Book, bool) {
	for _, b := range books {
		if b.ID == id {
			return b, true
		}
	}
	return Book{}, false
}

func TestCreateReturnsSavedBookWithRealID(t *testing.T) {
	api := newAPI(t)
	saved := create(t, api, Book{Titol: "Tirant lo Blanc", Autor: "Joanot Martorell"})
	if saved.ID == 0 {
		t.Fatal("id = 0")
	}
	if got, ok := find(list(t, api), saved.ID); !ok || got != saved {
		t.Fatalf("GET /books tiene %+v, quiero %+v", got, saved)
	}
}

func TestUpdateReturnsSavedBook(t *testing.T) {
	api := newAPI(t)
	book := create(t, api, Book{Titol: "Abans"})
	book.Titol, book.Notes = "Després", "nota"

	res := call(api, "PUT", path(book.ID), book)

	if res.Code != http.StatusOK {
		t.Fatalf("PUT = %d, quiero 200", res.Code)
	}
	if got := decode[Book](t, res); got != book {
		t.Fatalf("PUT devuelve %+v, quiero %+v", got, book)
	}
}

func TestUnknownIDReturns404(t *testing.T) {
	api := newAPI(t)
	for _, method := range []string{"PUT", "DELETE"} {
		if res := call(api, method, path(999999999), Book{Titol: "x"}); res.Code != http.StatusNotFound {
			t.Errorf("%s = %d, quiero 404", method, res.Code)
		}
	}
}

// El setval que había al borrar reutilizaba el id más alto.
func TestDeletedIDIsNotReused(t *testing.T) {
	api := newAPI(t)
	old := create(t, api, Book{Titol: "vell"})
	if res := call(api, "DELETE", path(old.ID), nil); res.Code != http.StatusOK {
		t.Fatalf("DELETE = %d, quiero 200", res.Code)
	}
	if next := create(t, api, Book{Titol: "nou"}); next.ID <= old.ID {
		t.Fatalf("id nuevo %d, quiero mayor que %d", next.ID, old.ID)
	}
}

func TestListIsOrderedByID(t *testing.T) {
	api := newAPI(t)
	first := create(t, api, Book{Titol: "a"})
	create(t, api, Book{Titol: "b"})
	// Un UPDATE mueve la fila al final en Postgres si no hay ORDER BY.
	call(api, "PUT", path(first.ID), first)

	books := list(t, api)
	for i := 1; i < len(books); i++ {
		if books[i-1].ID >= books[i].ID {
			t.Fatalf("id %d antes que %d", books[i-1].ID, books[i].ID)
		}
	}
}

func TestTextFieldsAreTrimmed(t *testing.T) {
	api := newAPI(t)
	padded := Book{Titol: " t ", Autor: " a ", Prestatge: " 1 ", Posicio: " 2 ", Habitacio: "Gemma/Pol ", Tipus: " Poesia", Editorial: "e\t", Idioma: "Català;Llatí ", Notes: " n\n"}
	want := Book{Titol: "t", Autor: "a", Prestatge: "1", Posicio: "2", Habitacio: "Gemma/Pol", Tipus: "Poesia", Editorial: "e", Idioma: "Català;Llatí", Notes: "n"}

	saved := create(t, api, padded)
	want.ID = saved.ID
	if got, _ := find(list(t, api), saved.ID); got != want {
		t.Errorf("POST guarda %+v, quiero %+v", got, want)
	}

	call(api, "PUT", path(saved.ID), padded)
	if got, _ := find(list(t, api), saved.ID); got != want {
		t.Errorf("PUT guarda %+v, quiero %+v", got, want)
	}
}
