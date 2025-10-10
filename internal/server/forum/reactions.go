package forum

import (
	"encoding/json"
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

	err = m.DB.UpdateOrCreate(&reaction, "post_id = "+post)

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
		"post_id = "+postID+
			` AND user_id = `+strconv.Itoa(int(userID)))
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
	reactions, err := models.FetchAll[models.Reaction](m.DB.DB, "where post_id = "+postID)
	if err != nil {
		ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
		log.Println("Error indexing reactions:", err)
		return
	}
	err = json.NewEncoder(w).Encode(len(reactions))
	if err != nil {
		ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
		log.Println("Error indexing reactions:", err)
		return
	}
}
