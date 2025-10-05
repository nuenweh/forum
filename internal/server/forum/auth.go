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

	if credentials.Name == "" && credentials.Email == "" {
		ErrorHandler(w, "Bad request: no username provided", http.StatusBadRequest)
		return
	}

	if credentials.Name == "" {
		credentials.Name = credentials.Email
	}

	var user models.User
	err := m.db.Fetch(&user, "name = '"+credentials.Name+"' OR email = '"+credentials.Name+"'")
	if errors.Is(err, sql.ErrNoRows) {
		ErrorHandler(w, "No such username or email", http.StatusUnauthorized)
		return
	}
	if err != nil {
		ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
		log.Println(err)
		return
	}

	if pwdhash.CheckPassword(user.Password, credentials.Password) != nil {
		ErrorHandler(w, "Wrong password", http.StatusUnauthorized)
		return
	}

	csrfToken := randomString(32)

	sesh := Session{UserID: user.ID, Expires: time.Now().Add(SESSION_EXPIRE_DURATION)}

	fmt.Println("user successfully logged in:", credentials.Name)
	fmt.Println("session expires at:", sesh.Expires.UTC())
	fmt.Println()

	m.sessions.Save(csrfToken, sesh)

	http.SetCookie(w, &http.Cookie{
		Name:     "sessionid",
		Value:    csrfToken,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
		Path:     "/",
		Expires:  sesh.Expires,
	})
	w.Header().Set("Content-Type", "application/json")

	w.Write([]byte(`{"status":"logged in"}`))
}

func (m *Forum) Register(w http.ResponseWriter, r *http.Request) {
	var credentials models.User
	if err := json.NewDecoder(r.Body).Decode(&credentials); err != nil {
		ErrorHandler(w, "Bad request: error parsing json", http.StatusBadRequest)
		return
	}

	fmt.Println("After json decoding:", "Name:", credentials.Name, "Email:", credentials.Email)

	invalidFields := validateCredentials(credentials)
	if len(invalidFields) > 0 {
		fmt.Println("Validation failed")
		ErrorHandler(w, "Bad request: "+strings.Join(invalidFields, ", "), http.StatusBadRequest)
		return
	}

	fmt.Println("Validation success")

	hashed, err := pwdhash.HashPassword(credentials.Password)
	if err != nil {
		ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
		log.Println("Error hashing password:", err)
		return
	}

	fmt.Println("After password hash:", "Name:", credentials.Name, "Email:", credentials.Email)

	credentials.Password = hashed
	err = m.db.Create(&credentials)
	if err != nil {
		if sqliteErr, ok := err.(sqlite3.Error); ok && sqliteErr.ExtendedCode == sqlite3.ErrConstraintUnique {
			ErrorHandler(w, "Username or e-mail is already taken", http.StatusConflict)
			return
		}

		ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
		log.Printf(`Error registering user "%s", "%s": %v\n`, credentials.Email, credentials.Name, err)
		return
	}

	err = m.db.Fetch(&credentials, `name = '`+credentials.Name+`'`)
	if err != nil {
		ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
		log.Printf(`Error fetching user "%s", "%s" after creating: %v\n`, credentials.Email, credentials.Name, err)
		return
	}

	csrfToken := randomString(32)
	sesh := Session{UserID: credentials.ID, Expires: time.Now().Add(SESSION_EXPIRE_DURATION)}
	m.sessions.Save(csrfToken, sesh)

	http.SetCookie(w, &http.Cookie{
		Name:     "sessionid",
		Value:    csrfToken,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
		Path:     "/",
		Expires:  sesh.Expires,
	})

	w.Header().Set("Content-Type", "application/json")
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
	UserID  uint
	Expires time.Time
}

const SESSION_EXPIRE_DURATION = time.Hour * 24 * 30 * 6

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
