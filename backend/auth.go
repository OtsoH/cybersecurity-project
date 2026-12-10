package main

import (
	"crypto/md5"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"log"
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
		log.Printf("register: %v", err)
		writeError(w, http.StatusInternalServerError, "could not register")
		return
	}
	_, err = db.Exec("INSERT INTO users (username, password_hash) VALUES (?, ?)", c.Username, hash)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			writeError(w, http.StatusConflict, "username is taken")
			return
		}
		log.Printf("register: %v", err)
		writeError(w, http.StatusInternalServerError, "could not register")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"username": c.Username})
}

// newToken returns 32 random bytes, hex encoded.
func newToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func handleLogin(w http.ResponseWriter, r *http.Request) {
	var c credentials
	if err := readJSON(r, &c); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request")
		return
	}
	var userID int64
	var hash string
	err := db.QueryRow("SELECT id, password_hash FROM users WHERE username = ?", c.Username).Scan(&userID, &hash)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		log.Printf("login: %v", err)
		writeError(w, http.StatusInternalServerError, "could not log in")
		return
	}
	if err != nil || !checkPassword(hash, c.Password) {
		// FLAW 5: A09 Security Logging and Monitoring Failures. Failed logins are
		// not logged, so brute force or password guessing leaves no trace.
		// FIX 5: log the failed attempt (never the password). Uncomment:
		// log.Printf("login failed: username=%q ip=%s", c.Username, r.RemoteAddr)
		writeError(w, http.StatusUnauthorized, "invalid username or password")
		return
	}

	token, err := newToken()
	if err == nil {
		_, err = db.Exec("INSERT INTO sessions (token, user_id) VALUES (?, ?)", token, userID)
	}
	if err != nil {
		log.Printf("login: %v", err)
		writeError(w, http.StatusInternalServerError, "could not log in")
		return
	}
	// FLAW 5: successful logins are not logged either.
	// FIX 5: log the successful login. Uncomment:
	// log.Printf("login ok: username=%q ip=%s", c.Username, r.RemoteAddr)

	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	writeJSON(w, http.StatusOK, map[string]string{"username": c.Username})
}

// currentUser looks up the user for the request's session cookie.
func currentUser(r *http.Request) (userID int64, username string, ok bool) {
	c, err := r.Cookie("session")
	if err != nil {
		return 0, "", false
	}
	err = db.QueryRow(
		"SELECT users.id, users.username FROM sessions JOIN users ON users.id = sessions.user_id WHERE sessions.token = ?",
		c.Value,
	).Scan(&userID, &username)
	return userID, username, err == nil
}

func handleMe(w http.ResponseWriter, r *http.Request) {
	_, username, ok := currentUser(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "not logged in")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"username": username})
}

func handleLogout(w http.ResponseWriter, r *http.Request) {
	if _, _, ok := currentUser(r); !ok {
		writeError(w, http.StatusUnauthorized, "not logged in")
		return
	}
	// FLAW 4: A07 Identification and Authentication Failures. Logout only expires
	// the browser cookie. The session row stays in the database, so a copied or
	// stolen token keeps working after the user has logged out.
	// FIX 4: delete the session on the server. Uncomment:
	// c, _ := r.Cookie("session")
	// if _, err := db.Exec("DELETE FROM sessions WHERE token = ?", c.Value); err != nil {
	// 	log.Printf("logout: %v", err)
	// 	writeError(w, http.StatusInternalServerError, "could not log out")
	// 	return
	// }
	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	w.WriteHeader(http.StatusNoContent)
}
