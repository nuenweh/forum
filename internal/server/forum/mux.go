package forum

import (
	"database/sql"
	"forum/internal/models"
	"net/http"
)

type Forum struct {
	*http.ServeMux
	db       *models.DB
	sessions *Sessions
}

func New(db *sql.DB) *Forum {
	sessions := newSessions()
	m := &Forum{
		ServeMux: http.NewServeMux(),
		db:       &models.DB{DB: db},
		sessions: sessions,
	}

	patternFunctions := map[string]http.HandlerFunc{
		"GET /": ServeHTML("index.html"),

		"GET /login":     ServeHTML("login.html"),
		"POST /login":    m.Login,
		"POST /register": m.Register,

		"GET /posts/create": m.PostCreate,
		"GET /posts/edit":   m.PostEdit,
		"GET /posts":        m.PostIndex,
		"GET /posts/{id}":   m.PostShow,

		"POST /posts":        m.PostStore,
		"DELETE /posts/{id}": m.PostDestroy,
		"PUT /posts/{id}":    m.PostUpdate,
		"PATCH /posts/{id}":  m.PostUpdate,

		"POST /posts/{id}/react":   m.ReactionStore,
		"DELETE /posts/{id}/react": m.ReactionDestroy,

		"GET /posts/{id}/comments":  m.CommentIndex,
		"POST /posts/{id}/comments": m.CommentStore,
		"DELETE /comments/{id}":     m.CommentDestroy,
		"PUT /comments/{id}":        m.CommentUpdate,
		"PATCH /comments/{id}":      m.CommentUpdate,

		"GET /posts/{id}/likes":    m.ReactionIndex,
		"POST /posts/{id}/likes":   m.ReactionStore,
		"DELETE /posts/{id}/likes": m.ReactionDestroy,
	}
	for pattern, fn := range patternFunctions {
		m.HandleFunc(pattern, fn)
	}
	fs := http.FileServer(http.Dir("static"))
	m.Handle("GET /static/", http.StripPrefix("/static", fs))
	return m
}
