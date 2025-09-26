package handlers

import (
	"database/sql"
	"net/http"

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

	patternFunctions := map[string]func(w http.ResponseWriter, r *http.Request){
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

		"POST /posts/{id}/react":   m.React,
		"DELETE /posts/{id}/react": m.Unreact,
	}
	for pattern, fn := range patternFunctions {
		m.HandleFunc(pattern, fn)
	}
	return m
}
