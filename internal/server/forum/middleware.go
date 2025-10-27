package forum

import (
	"database/sql"
	"errors"
	"fmt"
	"forum/internal/models"
	"log"
	"net/http"
	"time"
)

type Middleware func(handler http.HandlerFunc, forum *Forum) http.HandlerFunc

func WithMiddleware(mux *Forum, handler http.HandlerFunc, middlewares ...Middleware) http.HandlerFunc {
	for i := len(middlewares) - 1; i >= 0; i-- {
		mw := middlewares[i]
		handler = mw(handler, mux)
	}
	return handler
}

func (m *Forum) Auth(handler http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("sessionid")
		if err != nil {
			return
		}

		sesh := models.Session{}
		err = m.DB.Fetch(&sesh, "token = ?", cookie.Value)
		if errors.Is(err, sql.ErrNoRows) {
			ErrorHandler(w, r, "Unauthorized", http.StatusUnauthorized)
			return
		}
		if err != nil {
			ErrorHandler(w, r, "Internal server error", http.StatusInternalServerError)
			return
		}
		handler(w, r)
	}
}

func (m *Forum) NoAuth(handler http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("sessionid")
		if err != nil {
			handler(w, r)
			return
		}
		sesh := models.Session{}
		err = m.DB.Fetch(&sesh, "token = ?", cookie.Value)
		fmt.Println(sesh, err)
		if errors.Is(err, sql.ErrNoRows) {
			handler(w, r)
			return
		}
		if err != nil {
			ErrorHandler(w, r, "Internal server error", http.StatusInternalServerError)
			return
		}
		fmt.Println("redirecting", sesh)
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}

func (m *Forum) CookieToUserID(r *http.Request) (user uint, ok bool) {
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

func (m *Forum) PostOwner(handler http.HandlerFunc) http.HandlerFunc {
	return m.Auth(
		func(w http.ResponseWriter, r *http.Request) {
			var post models.Post
			id := r.PathValue("id")
			userID, _ := m.CookieToUserID(r)
			err := m.DB.Fetch(&post, "id = ?", id)
			if errors.Is(err, sql.ErrNoRows) {
				ErrorHandler(w, r, "Post not found", http.StatusNotFound)
				return
			}
			if err != nil {
				ErrorHandler(w, r, "Internal server error", http.StatusInternalServerError)
				return
			}
			if post.PostedBy != userID {
				ErrorHandler(w, r, "You do not own this post", http.StatusForbidden)
				return
			}
			handler(w, r)
		})
}

func (m *Forum) IsCommentOwner(r *http.Request, id string) bool {
	userID, auth := m.CookieToUserID(r)
	if !auth {
		return false
	}

	var comment models.PostComment
	err := m.DB.Fetch(&comment, "id = ? AND posted_by = ?", id, userID)
	return err == nil && comment.PostedBy == userID
}
