package handlers

import (
	"forum/internal/server/models"
	"net/http"
	"time"
)

func (m *Mux) IsAuthorized(r *http.Request) (user string, ok bool) {
	cookie, err := r.Cookie("sessionid")
	if err != nil {
		return
	}

	sesh, ok := m.sessions.Read(cookie.Value)
	return sesh.Username, ok && time.Now().Before(sesh.Expires)
}

func (m *Mux) IsPostOwner(r *http.Request, postID string) bool {
	username, auth := m.IsAuthorized(r)
	if !auth {
		return false
	}
	var user models.User
	err := models.Fetch(m.db, &user, "name = "+"\""+username+"\"")

	if err != nil {
		return false
	}

	var post models.Post
	err = models.Fetch(m.db, &post, "id = "+postID)
	return err == nil && post.PostedBy == user.ID
}
