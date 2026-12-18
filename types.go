package main

import "strings"

type Book struct {
	ID        int    `json:"id"`
	Titol     string `json:"titol"`
	Autor     string `json:"autor"`
	Prestatge string `json:"prestatge"`
	Posicio   string `json:"posicio"`
	Habitacio string `json:"habitacio"`
	Tipus     string `json:"tipus"`
	Editorial string `json:"editorial"`
	Idioma    string `json:"idioma"`
	Notes     string `json:"notes"`
}

// fields devuelve los campos de texto en el orden de bookColumns.
func (b *Book) fields() []any {
	return []any{&b.Titol, &b.Autor, &b.Prestatge, &b.Posicio, &b.Habitacio, &b.Tipus, &b.Editorial, &b.Idioma, &b.Notes}
}

// trim recorta los espacios de todos los campos de texto.
func (b *Book) trim() {
	for _, f := range b.fields() {
		s := f.(*string)
		*s = strings.TrimSpace(*s)
	}
}

type LoginData struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}