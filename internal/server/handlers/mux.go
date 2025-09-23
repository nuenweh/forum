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
		"/login":       m.Login,
		"/post":        m.Post,
		"/post/create": m.PostCreate,
	}
	for pattern, fn := range patternFunctions {
		m.HandleFunc(pattern, fn)
	}
	return m
}
