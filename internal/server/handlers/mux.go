package handlers

import (
	"database/sql"
	"forum/internal/models"
	"net/http"

	"github.com/nuenweh/syncmap"
)

type Forum struct {
	*http.ServeMux
	db       *models.DB
	sessions *syncmap.SyncMap[string, Session]
}

func New(db *sql.DB) *Forum {
	store := syncmap.New[string, Session](1)
	m := &Forum{
		ServeMux: http.NewServeMux(),
		db:       &models.DB{DB: db},
		sessions: store,
	}

	patternFunctions := map[string]http.HandlerFunc{
		"GET /":          m.Home,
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
	return m
}
