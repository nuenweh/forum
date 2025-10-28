package forum

import (
	"database/sql"
	"encoding/json"
	"errors"
	"forum/internal/models"
	"net/http"
	"strconv"
)

func (m *Forum) ReactionStore(w http.ResponseWriter, r *http.Request) {
	userID, auth := m.CookieToUserID(r)
	if !auth {
		ErrorHandler(w, r, "Unauthorized", http.StatusUnauthorized)
		return
	}
	post := r.PathValue("id")
	var reaction = models.Reaction{}
	postID, err := strconv.Atoi(post)
	if err != nil {
		ErrorHandler(w, r, "id must be an integer", http.StatusBadRequest)
		return
	}
	err = json.NewDecoder(r.Body).Decode(&reaction)
	if err != nil {
		ErrorHandler(w, r, "JSON syntax error", http.StatusBadRequest)
		return
	}

	reaction.UserID = uint(userID)
	reaction.PostID = uint(postID)

	err = m.DB.UpdateOrCreate(&reaction, "user_id = ? AND post_id = ?", userID, post)

	if err != nil {
		ErrorHandler(w, r, "Internal server error", http.StatusInternalServerError, err)
		return
	}
	json.NewEncoder(w).Encode(nil)
}

func (m *Forum) ReactionDestroy(w http.ResponseWriter, r *http.Request) {
	postID := r.PathValue("id")
	userID, ok := m.CookieToUserID(r)
	if !ok {
		ErrorHandler(w, r, "Unauthorized", http.StatusUnauthorized)
		return
	}

	err := m.DB.Delete(
		&models.Reaction{},
		"post_id = ? AND user_id = ?", postID, userID)
	if errors.Is(err, sql.ErrNoRows) {
		ErrorHandler(w, r, "Reaction not found", http.StatusNotFound)
		return
	}
	if err != nil {
		ErrorHandler(w, r, "Internal server error", http.StatusInternalServerError, err)
		return
	}
}

func (m *Forum) ReactionIndex(w http.ResponseWriter, r *http.Request) {
	postID := r.PathValue("id")
	_, err := strconv.Atoi(postID)
	if err != nil {
		ErrorHandler(w, r, "Bad request", http.StatusBadRequest)
		return
	}
	likes, err := models.FetchAll[*models.Reaction](m.DB, "WHERE post_id = ? AND is_dislike = ?", postID, false)
	if err != nil {
		ErrorHandler(w, r, "Internal server error", http.StatusInternalServerError, err)
		return
	}

	dislikes, err := models.FetchAll[*models.Reaction](m.DB, "WHERE post_id = ? AND is_dislike = ?", postID, true)

	if err != nil {
		ErrorHandler(w, r, "Internal server error", http.StatusInternalServerError, err)
		return
	}

	user, ok := m.CookieToUserID(r)
	reaction := models.Reaction{}
	dislikePtr := &reaction.IsDislike
	if !ok {
		dislikePtr = nil
	} else {
		err := m.DB.Fetch(&reaction, "post_id = ? AND user_id = ?", postID, user)
		if errors.Is(err, sql.ErrNoRows) {
			dislikePtr = nil
		} else if err != nil {
			ErrorHandler(w, r, "Internal server error", http.StatusInternalServerError, err)
			return
		}
	}

	reactions := reactionResponse{
		len(likes), len(dislikes), dislikePtr,
	}
	err = json.NewEncoder(w).Encode(reactions)
	if err != nil {
		ErrorHandler(w, r, "Internal server error", http.StatusInternalServerError, err)
		return
	}
}

type reactionResponse struct {
	Likes        int   `json:"likes"`
	Dislikes     int   `json:"dislikes"`
	UserDisliked *bool `json:"user_disliked"`
}
