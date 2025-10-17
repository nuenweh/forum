package forum

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"forum/internal/models"
	"forum/internal/pwdhash"
	"io"
	"log"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/mattn/go-sqlite3"
)

func (m *Forum) ShowLoginForm(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		ErrorHandler(w, "Not found", http.StatusNotFound)
		return
	}
	if r.Method != http.MethodGet {
		ErrorHandler(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	data, err := os.Open("html/login.html")
	if err != nil {
		log.Println("Error serving home page:", err)
		ErrorHandler(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	io.Copy(w, data)
}

func (m *Forum) Login(w http.ResponseWriter, r *http.Request) {
	var credentials models.User
	if err := json.NewDecoder(r.Body).Decode(&credentials); err != nil {
		ErrorHandler(w, "Bad request: error parsing json", http.StatusBadRequest)
		return
	}

	credentials.Name = strings.TrimSpace(credentials.Name)
	credentials.Email = strings.TrimSpace(credentials.Email)

	if credentials.Name == "" && credentials.Email == "" {
		ErrorHandler(w, "Bad request: no username provided", http.StatusBadRequest)
		return
	}

	name := credentials.Name

	if name == "" {
		name = credentials.Email
	}

	var user models.User
	err := m.DB.Fetch(&user, "name = ? COLLATE NOCASE OR email = ? COLLATE NOCASE", name, name)
	if errors.Is(err, sql.ErrNoRows) {
		ErrorHandler(w, "No such username or email", http.StatusUnauthorized)
		return
	}
	if err != nil {
		ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
		log.Println("Error logging user in:", err)
		return
	}

	if pwdhash.CheckPassword(user.Password, credentials.Password) != nil {
		ErrorHandler(w, "Incorrect password", http.StatusUnauthorized)
		return
	}

	csrfToken := randomString(32)

	sesh := models.Session{UserID: user.ID, Token: csrfToken, ExpiresAt: time.Now().Add(SessionExpireDuration)}

	err = m.DB.UpdateOrCreate(&sesh, "user_id = ?", user.ID)
	if err != nil {
		ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
		log.Println("Error saving session (UpdateOrCreate):", err)
		return
	}

	fmt.Println("user successfully logged in:", credentials.Name)
	fmt.Println("session expires at:", sesh.ExpiresAt.UTC())
	fmt.Println()

	w.Header().Set("Content-Type", "application/json")

	http.SetCookie(w, &http.Cookie{
		Name:     "sessionid",
		Value:    csrfToken,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
		Path:     "/",
		Expires:  sesh.ExpiresAt,
	})

	json.NewEncoder(w).Encode(map[string]any{
		"name":   credentials.Name,
		"email":  credentials.Email,
		"userID": credentials.ID,
	})
}

func (m *Forum) Register(w http.ResponseWriter, r *http.Request) {
	var credentials models.User
	if err := json.NewDecoder(r.Body).Decode(&credentials); err != nil {
		ErrorHandler(w, "Bad request: error parsing json", http.StatusBadRequest)
		return
	}

	invalidFields := validateCredentials(credentials)
	if len(invalidFields) > 0 {
		ErrorHandler(w, strings.Join(invalidFields, ", "), http.StatusBadRequest)
		return
	}

	hashed, err := pwdhash.HashPassword(credentials.Password)
	if err != nil {
		ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
		log.Println("Error hashing password:", err)
		return
	}

	credentials.Password = hashed
	_, err = m.DB.Create(&credentials)
	if err != nil {
		if sqliteErr, ok := err.(sqlite3.Error); ok && sqliteErr.ExtendedCode == sqlite3.ErrConstraintUnique {
			ErrorHandler(w, "Username or e-mail is already taken", http.StatusConflict)
			return
		}

		ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
		log.Printf(`Error registering user "%s", "%s": %v\n`, credentials.Email, credentials.Name, err)
		return
	}

	err = m.DB.Fetch(&credentials, `name = ?`, credentials.Name)
	if err != nil {
		ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
		log.Printf(`Error fetching user "%s", "%s" after creating: %v\n`, credentials.Email, credentials.Name, err)
		return
	}

	csrfToken := randomString(32)
	sesh := models.Session{
		UserID:    credentials.ID,
		Token:     csrfToken,
		ExpiresAt: time.Now().Add(SessionExpireDuration),
	}
	_, err = m.DB.Create(&sesh)
	if err != nil {
		ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
		log.Println("Error saving session:", err)
		return
	}

	fmt.Println("user successfully registered:", credentials.Name)
	fmt.Println("session expires at:", sesh.ExpiresAt.UTC())
	fmt.Println()

	w.Header().Set("Content-Type", "application/json")

	http.SetCookie(w, &http.Cookie{
		Name:     "sessionid",
		Value:    csrfToken,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
		Path:     "/",
		Expires:  sesh.ExpiresAt,
	})

	json.NewEncoder(w).Encode(map[string]any{
		"name":   credentials.Name,
		"email":  credentials.Email,
		"userID": credentials.ID,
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

const SessionExpireDuration = time.Hour * 24 * 30 * 6

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

func validateCredentials(creds models.User) []string {
	var errs []string

	if creds.Email == "" {
		errs = append(errs, "no email provided")
	} else if !emailRegex.MatchString(creds.Email) {
		errs = append(errs, "bad email format")
	}

	if creds.Name == "" {
		errs = append(errs, "no username provided")
	} else if len(creds.Name) > 32 {
		errs = append(errs, "username must be under 32 characters")
	}

	if creds.Password == "" {
		errs = append(errs, "no password provided")
	} else if len(creds.Password) < 8 {
		errs = append(errs, "password must be at least 8 characters")
	}

	return errs
}

func (m *Forum) Logout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("sessionid")
	if err == http.ErrNoCookie || cookie == nil {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"no session"}`))
		return
	}
	sesh := models.Session{}
	err = m.DB.Fetch(&sesh, "token = ?", cookie.Value)

	if errors.Is(err, sql.ErrNoRows) {
		ErrorHandler(w, "You are not logged in", http.StatusUnauthorized)
		return
	}

	if err != nil {
		ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
		log.Println("Error fetching session from DB:", err)
		return
	}

	err = m.DB.Delete(&sesh, "token = ?", cookie.Value)

	if errors.Is(err, sql.ErrNoRows) {
		ErrorHandler(w, "Session cookie is empty", http.StatusUnauthorized)
		return
	}

	if err != nil {
		log.Println("Error deleting session from DB:", err)
		ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "sessionid",
		Value:    "",
		Path:     "/",
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	})

	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"status":"logged out"}`))
	fmt.Println("Successful logout for", sesh.UserID)
}

func (m *Forum) CheckSession(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("sessionid")
	if err == http.ErrNoCookie || cookie == nil {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"no session"}`))
		return
	}
	sesh := models.Session{}
	err = m.DB.Fetch(&sesh, "token = ?", cookie.Value)

	if errors.Is(err, sql.ErrNoRows) {
		ErrorHandler(w, "You are not logged in", http.StatusUnauthorized)
		return
	}

	if err != nil {
		ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
		log.Println("Error fetching session from DB:", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"status":"logged in"}`))
}
