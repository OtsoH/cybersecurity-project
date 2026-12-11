package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
)

const (
	addr    = ":8080"
	distDir = "../frontend/dist"
)

var db *sql.DB

func main() {
	var err error
	db, err = openDB()
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})
	mux.HandleFunc("POST /api/register", handleRegister)
	mux.HandleFunc("POST /api/login", handleLogin)
	mux.HandleFunc("GET /api/me", handleMe)
	mux.HandleFunc("POST /api/logout", handleLogout)
	mux.HandleFunc("GET /api/notes", handleListNotes)
	mux.HandleFunc("POST /api/notes", handleCreateNote)
	mux.HandleFunc("GET /api/notes/{id}", handleGetNote)
	mux.HandleFunc("DELETE /api/notes/{id}", handleDeleteNote)
	mux.Handle("/", http.FileServer(http.Dir(distDir)))

	log.Printf("listening on http://localhost%s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}

func readJSON(r *http.Request, v any) error {
	return json.NewDecoder(r.Body).Decode(v)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
