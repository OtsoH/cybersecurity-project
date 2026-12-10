package main

import (
	"database/sql"
	"log"
	"net/http"
)

const addr = ":8080"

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

	log.Printf("listening on http://localhost%s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
