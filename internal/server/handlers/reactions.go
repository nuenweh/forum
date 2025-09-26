package handlers

import (
	"encoding/json"
	"forum/internal/models"
	"log"
	"net/http"
	"strconv"
)

func (m *Mux) React(w http.ResponseWriter, r *http.Request) {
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

	err = models.UpdateOrCreate(m.db, &reaction, "post_id = "+post)

	if err != nil {
		ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
		log.Println("Error reacting:", err)
		return
	}
}

func (m *Mux) Unreact(w http.ResponseWriter, r *http.Request) {
	postID := r.PathValue("id")
	userID, ok := m.IsAuthorized(r)
	if !ok {
		ErrorHandler(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	err := models.Delete(
		m.db, &models.Reaction{},
		"post_id = "+postID+
			` AND user_id = `+strconv.Itoa(int(userID)))
	if err != nil {
		ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
		log.Println("Error unreacting:", err)
		return
	}
}
