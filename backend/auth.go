package main

import (
	"crypto/md5"
	"encoding/hex"
	"net/http"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

var _, _ = md5.Sum, bcrypt.DefaultCost // keeps both imports so FLAW 2 and FIX 2 each compile

func hashPassword(password string) (string, error) {
	// FLAW 2: A02 Cryptographic Failures. Passwords are stored as unsalted MD5,
	// which is fast to brute force and can be looked up in rainbow tables.
	sum := md5.Sum([]byte(password))
	return hex.EncodeToString(sum[:]), nil
	// FIX 2: use bcrypt (salted, slow). Comment out the two FLAW lines above and uncomment:
	// h, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	// return string(h), err
}

func checkPassword(hash, password string) bool {
	// FLAW 2: compare against the unsalted MD5 hash.
	sum := md5.Sum([]byte(password))
	return hex.EncodeToString(sum[:]) == hash
	// FIX 2: compare with bcrypt. Comment out the two FLAW lines above and uncomment:
	// return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

type credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func handleRegister(w http.ResponseWriter, r *http.Request) {
	var c credentials
	if err := readJSON(r, &c); err != nil || c.Username == "" || c.Password == "" {
		writeError(w, http.StatusBadRequest, "username and password are required")
		return
	}
	hash, err := hashPassword(c.Password)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not register")
		return
	}
	_, err = db.Exec("INSERT INTO users (username, password_hash) VALUES (?, ?)", c.Username, hash)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			writeError(w, http.StatusConflict, "username is taken")
			return
		}
		writeError(w, http.StatusInternalServerError, "could not register")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"username": c.Username})
}
