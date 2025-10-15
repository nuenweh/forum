package forum

import (
	"database/sql"
	"errors"
	"forum/internal/models"
	"log"
	"net/http"
	"strconv"
	"time"
)

func (m *Forum) IsAuthorized(r *http.Request) (user uint, ok bool) {
	cookie, err := r.Cookie("sessionid")
	if err != nil {
		return
	}

	sesh := models.Session{}
	err = m.DB.Fetch(&sesh, "token = ?", cookie.Value)
	if errors.Is(err, sql.ErrNoRows) {
		return
	}
	if err != nil {
		log.Println("Error fetching session from DB:", err)
		return
	}
	return sesh.UserID, time.Now().Before(sesh.ExpiresAt)
}

func (m *Forum) IsPostOwner(r *http.Request, id string) bool {
	userID, auth := m.IsAuthorized(r)
	if !auth {
		return false
	}

	var post models.Post
	err := m.DB.Fetch(&post, "id = "+id+" AND posted_by = "+strconv.FormatUint(uint64(userID), 10))
	return err == nil && post.PostedBy == userID
}

func (m *Forum) IsCommentOwner(r *http.Request, id string) bool {
	userID, auth := m.IsAuthorized(r)
	if !auth {
		return false
	}

	var comment models.PostComment
	err := m.DB.Fetch(&comment, "id = "+id+" AND posted_by = "+strconv.FormatUint(uint64(userID), 10))
	return err == nil && comment.PostedBy == userID
}
