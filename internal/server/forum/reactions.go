package forum

import (
	"database/sql"
	"encoding/json"
	"errors"
	"forum/internal/models"
	"log"
	"net/http"
	"strconv"
)

func (m *Forum) ReactionStore(w http.ResponseWriter, r *http.Request) {
	userID, auth := m.IsAuthorized(r)
	if !auth {
		ErrorHandler(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	post := r.PathValue("id")
	var reaction = models.Reaction{}
	postID, err := strconv.Atoi(post)
	if err != nil {
		ErrorHandler(w, "Bad request: id must be an integer", http.StatusBadRequest)
		return
	}
	err = json.NewDecoder(r.Body).Decode(&reaction)
	if err != nil {
		ErrorHandler(w, "Bad request: wrong json", http.StatusBadRequest)
		return
	}

	reaction.UserID = uint(userID)
	reaction.PostID = uint(postID)

	err = m.DB.UpdateOrCreate(&reaction, "post_id = ?", post)

	if err != nil {
		ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
		log.Println("Error reacting:", err)
		return
	}
	json.NewEncoder(w).Encode(nil)
}

func (m *Forum) ReactionDestroy(w http.ResponseWriter, r *http.Request) {
	postID := r.PathValue("id")
	userID, ok := m.IsAuthorized(r)
	if !ok {
		ErrorHandler(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	err := m.DB.Delete(
		&models.Reaction{},
		"post_id = ? AND user_id = ?", postID, userID)
	if errors.Is(err, sql.ErrNoRows) {
		ErrorHandler(w, "Reaction not found", http.StatusNotFound)
		return
	}
	if err != nil {
		ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
		log.Println("Error unreacting:", err)
		return
	}
}

func (m *Forum) ReactionIndex(w http.ResponseWriter, r *http.Request) {
	postID := r.PathValue("id")
	_, err := strconv.Atoi(postID)
	if err != nil {
		ErrorHandler(w, "Bad request", http.StatusBadRequest)
		return
	}
	likes, err := models.FetchAll[*models.Reaction](m.DB, "WHERE post_id = ? AND is_dislike = ?", postID, false)
	if err != nil {
		ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
		log.Println("Error indexing reactions:", err)
		return
	}

	dislikes, err := models.FetchAll[*models.Reaction](m.DB, "WHERE post_id = ? AND is_dislike = ?", postID, true)

	if err != nil {
		ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
		log.Println("Error indexing reactions:", err)
		return
	}

	user, ok := m.IsAuthorized(r)
	reaction := models.Reaction{}
	ptr := &reaction.IsDislike
	if !ok {
		ptr = nil
	} else {
		err := m.DB.Fetch(&reaction, "post_id = ? AND user_id = ?", postID, user)
		if errors.Is(err, sql.ErrNoRows) {
			ptr = nil
		} else if err != nil {
			ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
			log.Println("Error fetching user reaction:", err)
			return
		}
	}

	reactions := struct {
		Likes     int   `json:"likes"`
		Dislikes  int   `json:"dislikes"`
		UserLiked *bool `json:"user_disliked"`
	}{
		len(likes), len(dislikes), ptr,
	}
	err = json.NewEncoder(w).Encode(reactions)
	if err != nil {
		ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
		log.Println("Error indexing reactions:", err)
		return
	}
}
