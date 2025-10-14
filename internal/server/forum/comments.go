package forum

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"forum/internal/models"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

func (m *Forum) CommentIndex(w http.ResponseWriter, r *http.Request) {
	postID := r.PathValue("id")
	comments, err := models.FetchAll[*models.PostComment](m.DB, "WHERE parent_id = "+postID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
		log.Println("Error fetching comments from database:", err)
		return
	}

	commentsWithUsers := make([]struct {
		ID       uint      `json:"id"`
		PostedBy string    `json:"posted_by"`
		Body     string    `json:"body"`
		PostedAt time.Time `json:"posted_at"`
	}, 0, len(comments))

	for _, comment := range comments {
		var user models.User
		err = m.DB.Fetch(&user, "id = "+strconv.FormatUint(uint64(comment.PostedBy), 10))
		if err != nil {
			ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
			fmt.Print("Error while fetching username for post ", comment.ID, ": ", err)
			return
		}

		commentsWithUsers = append(commentsWithUsers, struct {
			ID       uint      `json:"id"`
			PostedBy string    `json:"posted_by"`
			Body     string    `json:"body"`
			PostedAt time.Time `json:"posted_at"`
		}{
			ID:       comment.ID,
			PostedBy: user.Name,
			Body:     comment.Body,
			PostedAt: comment.PostedAt,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(commentsWithUsers)
	if err != nil {
		ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
		log.Println("Error encoding comments:", err)
		return
	}
}

func (m *Forum) CommentStore(w http.ResponseWriter, r *http.Request) {
	postPath := r.PathValue("id")
	postID, err := strconv.ParseUint(postPath, 0, 0)

	if err != nil {
		fmt.Println("Error parsing post ID:", err)
		ErrorHandler(w, "Invalid post ID: must be a positive integer", http.StatusBadRequest)
		return
	}

	var parent models.Post
	err = m.DB.Fetch(&parent, "id = "+postPath)

	if errors.Is(err, sql.ErrNoRows) {
		ErrorHandler(w, "Post does not exist", http.StatusNotFound)
		return
	}
	if err != nil {
		ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
		log.Println("Couldn't get parent post in CommentStore:", err)
		return
	}
	if parent.ParentID != nil {
		ErrorHandler(w, "Comment parent can't be a comment", http.StatusBadRequest)
		return
	}

	var comment models.PostComment
	err = json.NewDecoder(r.Body).Decode(&comment)

	if err != nil {
		ErrorHandler(w, "Bad request: invalid json", http.StatusBadRequest)
		return
	}

	if errs := validateComment(comment); len(errs) != 0 {
		ErrorHandler(w, "Bad request: "+strings.Join(errs, ", "), http.StatusBadRequest)
		return
	}

	userID, auth := m.IsAuthorized(r)
	if !auth {
		ErrorHandler(w, "Unathorized", http.StatusUnauthorized)
		return
	}

	comment.PostedBy = userID
	parentID := uint(postID)
	comment.ParentID = &parentID
	comment.ID, err = m.DB.Create(&comment)
	if err != nil {
		ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
		log.Printf("Error creating comment: %v", err)
		return
	}
	err = json.NewEncoder(w).Encode(comment.ID)
	if err != nil {
		ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
		log.Printf("Error creating comment: %v", err)
		return
	}
}

func (m *Forum) CommentDestroy(w http.ResponseWriter, r *http.Request) {
	commentID := r.PathValue("id")

	if !m.IsPostOwner(r, commentID) {
		ErrorHandler(w, "Forbidden", http.StatusForbidden)
		return
	}

	comment := models.PostComment{}
	err := m.DB.Fetch(&comment, "id = "+commentID)

	if errors.Is(err, sql.ErrNoRows) {
		ErrorHandler(w, "400", http.StatusBadRequest)
		return
	}
	if err != nil {
		ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
		log.Println("Can't destroy comment:", err)
		return
	}

	err = m.DB.Delete(&comment, "id = "+commentID)
	if err != nil {
		ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
		log.Println("Can't destroy comment:", err)
		return
	}
}

func (m *Forum) CommentUpdate(w http.ResponseWriter, r *http.Request) {
	commentPath := r.PathValue("id")

	id, err := strconv.Atoi(commentPath)

	if err != nil {
		ErrorHandler(w, "Bad request: comment ID must be integer", http.StatusBadRequest)
		return
	}

	if id < 0 {
		ErrorHandler(w, "Bad request: ID must be positive", http.StatusBadRequest)
		return
	}

	comment := models.PostComment{}
	err = json.NewDecoder(r.Body).Decode(&comment)

	if err != nil {
		ErrorHandler(w, "Bad request: invalid JSON", http.StatusBadRequest)
		return
	}

	if errs := validateComment(comment); len(errs) > 0 {
		ErrorHandler(w, "Bad request: "+strings.Join(errs, ", "), http.StatusBadRequest)
		return
	}

	if !m.IsCommentOwner(r, commentPath) {
		ErrorHandler(w, "Forbidden", http.StatusForbidden)
		return
	}

	err = m.DB.UpdateOrCreate(&comment, "id = "+commentPath)

	if err != nil {
		ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
		log.Println("Error updating comment", commentPath+"/"+commentPath, err)
	}
}

func validateComment(c models.PostComment) []string {
	result := []string{}
	if c.Body == "" {
		result = append(result, "comment body cannot be empty")
	}
	if utf8.RuneCountInString(c.Body) > 2000 {
		result = append(result, "comment cannot be more than 2000 characters long")
	}
	return result
}
