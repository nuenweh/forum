package forum

import (
	"forum/internal/models"
	"net/http"
	"strconv"
	"time"
)

func (m *Forum) IsAuthorized(r *http.Request) (user uint, ok bool) {
	cookie, err := r.Cookie("sessionid")
	if err != nil {
		return
	}

	sesh, ok := m.sessions.GetSession(cookie.Value)
	return sesh.UserID, ok && time.Now().Before(sesh.Expires)
}

func (m *Forum) IsPostOwner(r *http.Request, id string) bool {
	userID, auth := m.IsAuthorized(r)
	if !auth {
		return false
	}

	var post models.Post
	err := m.db.Fetch(&post, "id = "+id+" AND posted_by = "+strconv.FormatUint(uint64(userID), 10))
	return err == nil && post.PostedBy == userID
}

func (m *Forum) IsCommentOwner(r *http.Request, id string) bool {
	userID, auth := m.IsAuthorized(r)
	if !auth {
		return false
	}

	var comment models.PostComment
	err := m.db.Fetch(&comment, "id = "+id+" AND posted_by = "+strconv.FormatUint(uint64(userID), 10))
	return err == nil && comment.PostedBy == userID
}
