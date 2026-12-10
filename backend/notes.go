package main

import (
	"log"
	"net/http"
)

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
	rows, err := db.Query("SELECT id, title, body, created_at FROM notes WHERE user_id = ? ORDER BY id DESC", userID)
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
