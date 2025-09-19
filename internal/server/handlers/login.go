package handlers

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"sync"
)

type Mux struct {
	*http.ServeMux
	db       *sql.DB
	sessions *SessionStore
}

type SessionStore struct {
	mu       sync.RWMutex
	sessions map[string]string
}

func New(db *sql.DB) *Mux {
	store := &SessionStore{sessions: make(map[string]string)}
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
		ErrorHandler(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var creds struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&creds); err != nil {
		ErrorHandler(w, "invalid body", http.StatusBadRequest)
		return
	}

	if creds.Username != "admin" || creds.Password != "secret" {
		ErrorHandler(w, "invalid credentials", http.StatusUnauthorized)
		return
	}

	sessionID := randomString(32)

	csrfToken := randomString(32)

	m.sessions.mu.Lock()
	m.sessions.sessions[sessionID] = csrfToken
	m.sessions.mu.Unlock()

	http.SetCookie(w, &http.Cookie{
		Name:     "sessionid",
		Value:    sessionID,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
		Path:     "/",
	})

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"logged in"}`))
}

func (m *Mux) CSRFToken(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("sessionid")
	if err != nil {
		ErrorHandler(w, "not authenticated", http.StatusUnauthorized)
		return
	}

	m.sessions.mu.RLock()
	token, ok := m.sessions.sessions[cookie.Value]
	m.sessions.mu.RUnlock()
	if !ok {
		ErrorHandler(w, "invalid session", http.StatusUnauthorized)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"csrfToken": token})
}

func randomString(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func ErrorHandler(w http.ResponseWriter, msg string, code int) {
	http.Error(w, msg, code)
}
