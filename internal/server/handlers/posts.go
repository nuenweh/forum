package handlers

import (
	"encoding/json"
	"fmt"
	"forum/internal/server/models"
	"net/http"
)

func (m *Mux) Post(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		m.postShow(w, r)
	case http.MethodPost:
		m.postStore(w, r)
	case http.MethodDelete:
		m.postDestroy(w, r)
	case http.MethodPut, http.MethodPatch:
		m.postUpdate(w, r)
	default:
		ErrorHandler(w, "Method not allowed", 405)
	}
}

func (m *Mux) PostCreate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		ErrorHandler(w, "Method not allowed", 405)
		return
	}
	fmt.Println("Create:", r.URL.Path)
}

func (m *Mux) PostEdit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		ErrorHandler(w, "Method not allowed", 405)
		return
	}
	fmt.Println("Create:", r.URL.Path)
}

func (m *Mux) postShow(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Show:", r.URL.Path)
}

func (m *Mux) postStore(w http.ResponseWriter, r *http.Request) {
	username, auth := m.IsAuthorized(r)
	if !auth {
		ErrorHandler(w, "Unathorized", http.StatusUnauthorized)
		return
	}
	post := models.Post{}
	err := json.NewDecoder(r.Body).Decode(&post)

	if err != nil {
		ErrorHandler(w, fmt.Sprint("Bad request ", err), http.StatusBadRequest)
		return
	}

	user := models.User{}
	models.Scan(m.db, &user, "name = \""+username+"\"")

	fmt.Printf("%#v\n", user)
	post.PostedBy = user.ID
	err = models.Save(m.db, &post)
	if err != nil {
		ErrorHandler(w, fmt.Sprint("Failed to write to database: ", err), http.StatusInternalServerError)
		return
	}
}

func (m *Mux) postDestroy(w http.ResponseWriter, r *http.Request) {

}

func (m *Mux) postUpdate(w http.ResponseWriter, r *http.Request) {
}
