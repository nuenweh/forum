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
	DB *models.DB
}

func New(db *sql.DB) *Forum {
	m := &Forum{
		ServeMux: http.NewServeMux(),
		DB:       &models.DB{DB: db},
	}

	patternFunctions := map[string]http.HandlerFunc{
		"GET /": ServeHome,

		"GET /login":       m.NoAuth(ServeHTML("login.html")),
		"POST /login":      m.Login,
		"DELETE /login":    m.Logout,
		"GET /api/session": m.CheckSession,

		"GET /register":  m.NoAuth(ServeHTML("register.html")),
		"POST /register": m.Register,

		"GET /api/posts":         m.PostIndex,
		"GET /api/posts/{id}":    m.PostShow,
		"POST /api/posts":        m.Auth(m.PostStore),
		"DELETE /api/posts/{id}": m.PostOwner(m.PostDestroy),
		"PUT /api/posts/{id}":    m.PostOwner(m.PostUpdate),

		"GET /api/posts/{id}/comments":  m.CommentIndex,
		"POST /api/posts/{id}/comments": m.Auth(m.CommentStore),

		"GET /api/posts/{id}/reactions":    m.ReactionIndex,
		"POST /api/posts/{id}/reactions":   m.Auth(m.ReactionStore),
		"DELETE /api/posts/{id}/reactions": m.Auth(m.ReactionDestroy),

		"GET /api/tags":            m.TagsIndex,
		"GET /api/posts/{id}/tags": m.PostTagsIndex,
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
			ErrorHandler(w, r, "Forbidden", http.StatusForbidden)
			return
		}
		staticFilesHandler.ServeHTTP(w, r)
	})
	return m
}
