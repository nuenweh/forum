package forum

import (
	"database/sql"
	"forum/internal/models"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

type Forum struct {
	*http.ServeMux
	DB       *models.DB
	sessions *Sessions
}

func New(db *sql.DB) *Forum {
	sessions := newSessions()
	m := &Forum{
		ServeMux: http.NewServeMux(),
		DB:       &models.DB{DB: db},
		sessions: sessions,
	}

	patternFunctions := map[string]http.HandlerFunc{
		"GET /": ServeHome,

		"GET /login":    ServeHTML("login.html"),
		"POST /login":   m.Login,
		"DELETE /login": m.Logout,

		"GET /register":  ServeHTML("register.html"),
		"POST /register": m.Register,

		"GET /posts/create":      m.PostCreate,
		"GET /posts/edit":        m.PostEdit,
		"GET /api/posts":         m.PostIndex,
		"GET /api/posts/{id}":    m.PostShow,
		"POST /api/posts":        m.PostStore,
		"DELETE /api/posts/{id}": m.PostDestroy,
		"PUT /api/posts/{id}":    m.PostUpdate,
		"PATCH /api/posts/{id}":  m.PostUpdate,

		"GET /api/posts/{id}/comments":  m.CommentIndex,
		"POST /api/posts/{id}/comments": m.CommentStore,
		"DELETE /api/comments/{id}":     m.CommentDestroy,
		"PUT /api/comments/{id}":        m.CommentUpdate,
		"PATCH /api/comments/{id}":      m.CommentUpdate,

		"GET /api/posts/{id}/reactions":    m.ReactionIndex,
		"POST /api/posts/{id}/reactions":   m.ReactionStore,
		"DELETE /api/posts/{id}/reactions": m.ReactionDestroy,
	}
	for pattern, fn := range patternFunctions {
		m.HandleFunc(pattern, fn)
	}

	staticFilesLocation := "static"
	fs := http.FileServer(http.FS(os.DirFS(staticFilesLocation)))
	staticFilesHandler := http.StripPrefix("/static/", fs)
	m.HandleFunc("GET /static/", func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/static/")
		path = filepath.Join(staticFilesLocation, path)
		if path == staticFilesLocation {
			ErrorHandler(w, "Forbidden", http.StatusForbidden)
			return
		}
		staticFilesHandler.ServeHTTP(w, r)
	})
	return m
}
