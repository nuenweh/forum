package handlers

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"forum/internal/server/models"
	"log"
	"net/http"
	"time"

	"github.com/nuenweh/syncmap"
)

type Mux struct {
	*http.ServeMux
	db       *sql.DB
	sessions *syncmap.SyncMap[string, Session]
}

func New(db *sql.DB) *Mux {
	store := syncmap.New[string, Session](1)
	m := &Mux{
		ServeMux: http.NewServeMux(),
		db:       db,
		sessions: store,
	}
	m.HandleFunc("/login", m.Login)
	m.HandleFunc("/csrf-token", m.CSRFToken)
	return m
}

func (m *Mux) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		ErrorHandler(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var creds struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&creds); err != nil {
		ErrorHandler(w, "Invalid body", http.StatusBadRequest)
		return
	}

	var user models.User
	err := models.Scan(m.db, &user, "username = \""+creds.Username+"\"")
	if errors.Is(err, sql.ErrNoRows) {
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

	sesh := Session{Username: user.Username, Expires: time.Now().Add(SESSION_EXPIRE_TIME)}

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
