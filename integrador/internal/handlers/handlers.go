package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/JoaoAzevedo184/notesapp/internal/repository"
)

// Register liga as rotas usando o mux do Go 1.22 (método + path param).
// TODO ao longo do integrador:
//   - middleware de sessão/auth (cookies)
//   - templates HTML em vez de JSON
//   - cadastro/login com hash de senha + verificação por email
//   - captcha no cadastro
func Register(mux *http.ServeMux, store *repository.Mongo) {
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	mux.HandleFunc("GET /notes", func(w http.ResponseWriter, r *http.Request) {
		// placeholder: extrair userID da sessão e chamar store.ListNotes
		writeJSON(w, http.StatusOK, []string{})
	})

	mux.HandleFunc("POST /notes", func(w http.ResponseWriter, r *http.Request) {
		// placeholder: decodificar body, validar, store.CreateNote
		w.WriteHeader(http.StatusCreated)
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
