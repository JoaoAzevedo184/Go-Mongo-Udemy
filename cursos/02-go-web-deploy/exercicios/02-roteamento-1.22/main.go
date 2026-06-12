package main

import (
	"fmt"
	"log"
	"net/http"
)

// Exercício 02 — roteamento com o novo mux do Go 1.22
// Suporta método + path params no padrão: "GET /notes/{id}"

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "lista de notas")
	})

	mux.HandleFunc("GET /notes/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		fmt.Fprintf(w, "nota %s\n", id)
	})

	mux.HandleFunc("POST /notes", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		fmt.Fprintln(w, "nota criada")
	})

	log.Println("ouvindo em :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
