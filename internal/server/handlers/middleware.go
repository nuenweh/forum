package handlers

import (
	"forum/internal/models"
	"net/http"
	"strconv"
	"time"
)

func (m *Mux) IsAuthorized(r *http.Request) (user uint, ok bool) {
	cookie, err := r.Cookie("sessionid")
	if err != nil {
		return
	}

	sesh, ok := m.sessions.Read(cookie.Value)
	return sesh.UserID, ok && time.Now().Before(sesh.Expires)
}

func (m *Mux) IsPostOwner(r *http.Request, id string) bool {
	userID, auth := m.IsAuthorized(r)
	if !auth {
		return false
	}

	var post models.Post
	err := models.Fetch(m.db, &post, "id = "+id+" AND posted_by = "+strconv.FormatUint(uint64(userID), 10))
	return err == nil && post.PostedBy == userID
}

func (m *Mux) IsCommentOwner(r *http.Request, id string) bool {
	userID, auth := m.IsAuthorized(r)
	if !auth {
		return false
	}

	var comment models.PostComment
	err := models.Fetch(m.db, &comment, "id = "+id+" AND posted_by = "+strconv.FormatUint(uint64(userID), 10))
	return err == nil && comment.PostedBy == userID
}
