package handlers

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"forum/internal/server/models"
	"log"
	"net/http"
	"time"
)

func (m *Mux) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		ErrorHandler(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var creds struct {
		Name     string `json:"name"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&creds); err != nil {
		ErrorHandler(w, "Invalid body", http.StatusBadRequest)
		return
	}

	fmt.Println(creds)
	var user models.User
	err := models.Scan(m.db, &user, "name = \""+creds.Name+"\"")
	if errors.Is(err, sql.ErrNoRows) {
		fmt.Printf("%#v\n", user)
		ErrorHandler(w, "No such username or email", http.StatusUnauthorized)
		return
	}
	if err != nil {
		ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
		log.Println(err)
		return
	}

	if creds.Password != user.Password {
		ErrorHandler(w, "Wrong password", http.StatusUnauthorized)
		return
	}

	csrfToken := randomString(32)

	sesh := Session{Username: user.Name, Expires: time.Now().Add(SESSION_EXPIRE_TIME)}

	m.sessions.Insert(csrfToken, sesh)

	http.SetCookie(w, &http.Cookie{
		Name:     "sessionid",
		Value:    csrfToken,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
		Path:     "/",
	})

	w.Write([]byte(`{"status":"logged in"}`))
}

func (m *Mux) CSRFToken(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("sessionid")
	if err != nil {
		ErrorHandler(w, "not authenticated", http.StatusUnauthorized)
		return
	}

	token, ok := m.sessions.Read(cookie.Value)
	if !ok {
		ErrorHandler(w, "invalid session", http.StatusUnauthorized)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"username": token.Username,
	})
}

func randomString(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func ErrorHandler(w http.ResponseWriter, msg string, code int) {
	http.Error(w, msg, code)
}

type Session struct {
	Username string
	Expires  time.Time
}

const SESSION_EXPIRE_TIME = time.Hour * 24 * 30 * 6
