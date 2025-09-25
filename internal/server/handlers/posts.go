package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"forum/internal/server/models"
	"log"
	"net/http"
	"strconv"
	"strings"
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
}

func (m *Mux) PostEdit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		ErrorHandler(w, "Method not allowed", 405)
		return
	}
}

func (m *Mux) PostIndex(w http.ResponseWriter, r *http.Request) {
	posts, err := models.FetchAll[models.Post](m.db, "")
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
		log.Println(err)
		return
	}

	err = json.NewEncoder(w).Encode(posts)
	if err != nil {
		ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
		log.Println(err)
		return
	}
}

func (m *Mux) postShow(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/posts" {
		m.PostIndex(w, r)
		return
	}
	fmt.Println("Showing:", r.URL.Path)
	postID := getPostID(r)
	if postID == "" {
		ErrorHandler(w, "Not found", http.StatusNotFound)
		return
	}

	post := models.Post{}
	err := models.Fetch(m.db, &post, "id = "+postID)
	if errors.Is(err, sql.ErrNoRows) {
		ErrorHandler(w, "Not found", http.StatusNotFound)
		return
	}
	if err != nil {
		ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	err = json.NewEncoder(w).Encode(post)
	if err != nil {
		ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
		return
	}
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
	models.Fetch(m.db, &user, "name = \""+username+"\"")

	post.PostedBy = user.ID
	err = models.Create(m.db, &post)
	if err != nil {
		ErrorHandler(w, fmt.Sprint("Failed to write to database: ", err), http.StatusInternalServerError)
		return
	}
}

func (m *Mux) postDestroy(w http.ResponseWriter, r *http.Request) {
	postID := getPostID(r)

	if !m.IsPostOwner(r, postID) {
		ErrorHandler(w, "Forbidden", http.StatusForbidden)
		return
	}

	post := models.Post{}
	err := models.Fetch(m.db, &post, "id = "+postID)

	if errors.Is(err, sql.ErrNoRows) {
		ErrorHandler(w, "400", http.StatusBadRequest)
		return
	}
	if err != nil {
		ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	models.Delete(m.db, &post, "id = "+postID)
}

func (m *Mux) postUpdate(w http.ResponseWriter, r *http.Request) {
	postID := getPostID(r)

	if !m.IsPostOwner(r, postID) {
		ErrorHandler(w, "Forbidden", http.StatusForbidden)
		return
	}

	post := models.Post{}
	err := models.Fetch(m.db, &post, "id = "+postID)

	if errors.Is(err, sql.ErrNoRows) {
		ErrorHandler(w, "400", http.StatusBadRequest)
		return
	}
	if err != nil {
		ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	err = models.Update(m.db, &post, "id = "+postID)

	if err != nil {
		ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
		log.Println(err)
	}
}

func getPostID(r *http.Request) string {
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) != 3 {
		return ""
	}
	postID := parts[2]
	_, err := strconv.Atoi(postID)
	if err != nil {
		return ""
	}
	return postID
}
