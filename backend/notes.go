package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"strconv"
)

var _ = fmt.Sprintf // keeps the import so FIX 3 compiles

type note struct {
	ID        int64  `json:"id"`
	Title     string `json:"title"`
	Body      string `json:"body"`
	CreatedAt string `json:"created_at"`
}

func handleListNotes(w http.ResponseWriter, r *http.Request) {
	userID, _, ok := currentUser(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "not logged in")
		return
	}
	q := r.URL.Query().Get("q")
	// FLAW 3: A03 Injection. User input is concatenated into SQL, so
	// q = "' OR 1=1 --" returns every user's notes.
	query := fmt.Sprintf("SELECT id, title, body, created_at FROM notes WHERE user_id = %d AND title LIKE '%%%s%%' ORDER BY id DESC", userID, q)
	rows, err := db.Query(query)
	// FIX 3: use a parameterized query. Comment out the two FLAW lines above and uncomment:
	// rows, err := db.Query("SELECT id, title, body, created_at FROM notes WHERE user_id = ? AND title LIKE ? ORDER BY id DESC", userID, "%"+q+"%")
	if err != nil {
		log.Printf("list notes: %v", err)
		writeError(w, http.StatusInternalServerError, "could not load notes")
		return
	}
	defer rows.Close()
	notes := []note{}
	for rows.Next() {
		var n note
		if err := rows.Scan(&n.ID, &n.Title, &n.Body, &n.CreatedAt); err != nil {
			log.Printf("list notes: %v", err)
			writeError(w, http.StatusInternalServerError, "could not load notes")
			return
		}
		notes = append(notes, n)
	}
	writeJSON(w, http.StatusOK, notes)
}

func handleCreateNote(w http.ResponseWriter, r *http.Request) {
	userID, _, ok := currentUser(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "not logged in")
		return
	}
	var in struct {
		Title string `json:"title"`
		Body  string `json:"body"`
	}
	if err := readJSON(r, &in); err != nil || in.Title == "" {
		writeError(w, http.StatusBadRequest, "title is required")
		return
	}
	var n note
	err := db.QueryRow(
		"INSERT INTO notes (user_id, title, body) VALUES (?, ?, ?) RETURNING id, title, body, created_at",
		userID, in.Title, in.Body,
	).Scan(&n.ID, &n.Title, &n.Body, &n.CreatedAt)
	if err != nil {
		log.Printf("create note: %v", err)
		writeError(w, http.StatusInternalServerError, "could not save note")
		return
	}
	writeJSON(w, http.StatusCreated, n)
}

func handleGetNote(w http.ResponseWriter, r *http.Request) {
	userID, _, ok := currentUser(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "not logged in")
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusNotFound, "note not found")
		return
	}
	var n note
	// FLAW 1: A01 Broken Access Control. The note is loaded by id only, so any
	// logged-in user can read any other user's note by changing the id.
	err = db.QueryRow("SELECT id, title, body, created_at FROM notes WHERE id = ?", id).Scan(&n.ID, &n.Title, &n.Body, &n.CreatedAt)
	_ = userID // the FLAW query ignores the owner, so userID is otherwise unused
	// FIX 1: also match the owner. Comment out the two FLAW lines above and uncomment:
	// err = db.QueryRow("SELECT id, title, body, created_at FROM notes WHERE id = ? AND user_id = ?", id, userID).Scan(&n.ID, &n.Title, &n.Body, &n.CreatedAt)
	if err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "note not found")
		return
	}
	if err != nil {
		log.Printf("get note: %v", err)
		writeError(w, http.StatusInternalServerError, "could not load note")
		return
	}
	writeJSON(w, http.StatusOK, n)
}

func handleDeleteNote(w http.ResponseWriter, r *http.Request) {
	userID, _, ok := currentUser(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "not logged in")
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusNotFound, "note not found")
		return
	}
	res, err := db.Exec("DELETE FROM notes WHERE id = ? AND user_id = ?", id, userID)
	if err != nil {
		log.Printf("delete note: %v", err)
		writeError(w, http.StatusInternalServerError, "could not delete note")
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		writeError(w, http.StatusNotFound, "note not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
