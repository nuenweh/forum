package handlers

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"forum/internal/models"
	"forum/internal/pwdhash"
	"log"
	"net/http"
	"time"

	"github.com/mattn/go-sqlite3"
)

func (m *Mux) Login(w http.ResponseWriter, r *http.Request) {
	var creds models.User
	if err := json.NewDecoder(r.Body).Decode(&creds); err != nil {
		ErrorHandler(w, "Bad request: error parsing json", http.StatusBadRequest)
		return
	}

	var user models.User
	err := models.Fetch(m.db, &user, "name = '"+creds.Name+"'")
	if errors.Is(err, sql.ErrNoRows) {
		ErrorHandler(w, "No such username or email", http.StatusUnauthorized)
		return
	}
	if err != nil {
		ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
		log.Println(err)
		return
	}

	if pwdhash.CheckPassword(user.Password, creds.Password) != nil {
		ErrorHandler(w, "Wrong password", http.StatusUnauthorized)
		return
	}

	csrfToken := randomString(32)

	sesh := Session{UserID: user.ID, Expires: time.Now().Add(SESSION_EXPIRE_DURATION)}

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

func (m *Mux) Register(w http.ResponseWriter, r *http.Request) {
	var creds models.User
	if err := json.NewDecoder(r.Body).Decode(&creds); err != nil {
		ErrorHandler(w, "Bad request: error parsing json", http.StatusBadRequest)
		return
	}

	err := models.Create(m.db, &creds)

	if err != nil {
		if sqliteErr, ok := err.(sqlite3.Error); ok && sqliteErr.ExtendedCode == sqlite3.ErrConstraintUnique {
			ErrorHandler(w, "Username or e-mail is already taken", http.StatusConflict)
			return
		}

		ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
		log.Printf("Error registering user %s, %s: %v\n", creds.Email, creds.Name, err)
		return
	}

	csrfToken := randomString(32)

	sesh := Session{UserID: creds.ID, Expires: time.Now().Add(SESSION_EXPIRE_DURATION)}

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

func randomString(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func ErrorHandler(w http.ResponseWriter, msg string, code int) {
	http.Error(w, msg, code)
}

type Session struct {
	UserID  int
	Expires time.Time
}

const SESSION_EXPIRE_DURATION = time.Hour * 24 * 30 * 6
