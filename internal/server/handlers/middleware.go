package handlers

import (
	"forum/internal/server/models"
	"net/http"
	"strconv"
	"time"
)

func (m *Mux) IsAuthorized(r *http.Request) (user int, ok bool) {
	cookie, err := r.Cookie("sessionid")
	if err != nil {
		return
	}

	sesh, ok := m.sessions.Read(cookie.Value)
	return sesh.UserID, ok && time.Now().Before(sesh.Expires)
}

func (m *Mux) IsPostOwner(r *http.Request, postID string) bool {
	userID, auth := m.IsAuthorized(r)
	if !auth {
		return false
	}
	var user models.User
	err := models.Fetch(m.db, &user, "name = "+strconv.Itoa(userID))

	if err != nil {
		return false
	}

	var post models.Post
	err = models.Fetch(m.db, &post, "id = "+postID)
	return err == nil && post.PostedBy == user.ID
}
