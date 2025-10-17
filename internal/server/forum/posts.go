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
)

func (m *Forum) PostCreate(w http.ResponseWriter, r *http.Request) {
}

func (m *Forum) PostEdit(w http.ResponseWriter, r *http.Request) {
}

func (m *Forum) PostIndex(w http.ResponseWriter, r *http.Request) {
	tagName := r.URL.Query().Get("tag")
	var posts []*models.Post
	var err error
	if tagName == "" {
		posts, err = models.FetchAll[*models.Post](m.DB, "WHERE parent_id IS NULL ORDER BY id DESC")
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
			log.Println(err)
			return
		}
	} else {
		var tag models.Tag
		err = m.DB.Fetch(&tag, "name = ?", tagName)
		if errors.Is(err, sql.ErrNoRows) {
			ErrorHandler(w, "Tag not found", http.StatusNotFound)
			return
		}
		if err != nil {
			ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
			log.Printf("Error when indexing posts for tag %s: %s", tagName, err)
			return
		}
		postRelations, err := models.FetchAll[*models.PostTagRelation](m.DB, "where tag_id = ?", tag.ID)
		if errors.Is(err, sql.ErrNoRows) {
			ErrorHandler(w, "Tag not found", http.StatusNotFound)
			return
		}
		if err != nil {
			ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
			log.Printf("Error when indexing posts for tag %s: %s", tagName, err)
			return
		}
		if len(postRelations) == 0 {
			ErrorHandler(w, "Tag exists but no posts for it yet", http.StatusNotFound)
			return
		}
		for _, pr := range postRelations {
			var post models.Post
			err = m.DB.Fetch(&post, "id = ?", pr.PostID)
			if err != nil {
				ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
				log.Printf("Error when indexing posts for tag %s: %s", tagName, err)
				return
			}
			posts = append(posts, &post)
		}
	}

	postsWithUsers := make([]struct {
		ID       uint      `json:"id"`
		PostedBy string    `json:"posted_by"`
		Title    string    `json:"title"`
		Body     string    `json:"body"`
		PostedAt time.Time `json:"posted_at"`
	}, 0, len(posts))

	for _, post := range posts {
		var user models.User
		err = m.DB.Fetch(&user, "id = ?", post.PostedBy)
		if err != nil {
			ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
			fmt.Print("Error while fetching username for post ", post.ID, ": ", err)
			return
		}

		postsWithUsers = append(postsWithUsers, struct {
			ID       uint      `json:"id"`
			PostedBy string    `json:"posted_by"`
			Title    string    `json:"title"`
			Body     string    `json:"body"`
			PostedAt time.Time `json:"posted_at"`
		}{
			ID:       post.ID,
			PostedBy: user.Name,
			Title:    post.Title,
			Body:     post.Body,
			PostedAt: post.PostedAt,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(postsWithUsers)
	if err != nil {
		ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
		log.Println(err)
		return
	}
}

func (m *Forum) PostShow(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/posts" {
		m.PostIndex(w, r)
		return
	}
	postID := r.PathValue("id")
	if postID == "" {
		ErrorHandler(w, "Not found", http.StatusNotFound)
		return
	}

	_, err := strconv.Atoi(postID)

	if err != nil {
		ErrorHandler(w, "post ID must be a positive integer", http.StatusBadRequest)
	}

	post := models.Post{}
	err = m.DB.Fetch(&post, "id = ?", postID)
	if errors.Is(err, sql.ErrNoRows) {
		ErrorHandler(w, "Not found", http.StatusNotFound)
		return
	}
	if err != nil {
		ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
		log.Printf("Error showing post ID=%s:%v\n", postID, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(post)
	if err != nil {
		ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
		log.Printf("Error showing post ID=%s:%v\n", postID, err)
		return
	}
}

func (m *Forum) PostStore(w http.ResponseWriter, r *http.Request) {
	userID, auth := m.IsAuthorized(r)
	if !auth {
		ErrorHandler(w, "Unathorized", http.StatusUnauthorized)
		return
	}
	post := models.Post{}
	err := json.NewDecoder(r.Body).Decode(&post)

	if err != nil {
		ErrorHandler(w, "Bad request: invalid json", http.StatusBadRequest)
		return
	}

	post.PostedBy = userID

	fmt.Println("Got a post store:", post)

	if invalidFields := validatePost(post); len(invalidFields) != 0 {
		fmt.Println("It's inside of validation")
		fmt.Println("Validation errors:", strings.Join(invalidFields, ", "))
		ErrorHandler(w, "Bad request: "+strings.Join(invalidFields, ", "), http.StatusBadRequest)
		return
	}

	post.ID, err = m.DB.Create(&post)
	if err != nil {
		ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
		log.Printf("Error creating post: %v", err)
		return
	}
	json.NewEncoder(w).Encode(post.ID)
}

func (m *Forum) PostDestroy(w http.ResponseWriter, r *http.Request) {
	postID := r.PathValue("id")
	id, err := strconv.Atoi(postID)

	if err != nil {
		ErrorHandler(w, "Bad request: ID must be integer", http.StatusBadRequest)
		return
	}
	if id < 0 {
		ErrorHandler(w, "Bad request: ID must be positive", http.StatusBadRequest)
		return
	}

	if !m.IsPostOwner(r, postID) {
		ErrorHandler(w, "Forbidden", http.StatusForbidden)
		return
	}

	post := models.Post{}
	err = m.DB.Fetch(&post, "id = ?", postID)

	if errors.Is(err, sql.ErrNoRows) {
		ErrorHandler(w, "400", http.StatusBadRequest)
		return
	}
	if err != nil {
		ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
		log.Println("Error destroying post:", err)
		return
	}

	err = m.DB.Delete(&post, "id = ?", postID)
	if err != nil {
		ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
		log.Println("Error destroying post:", err)
		return
	}
}

func (m *Forum) PostUpdate(w http.ResponseWriter, r *http.Request) {
	postID := r.PathValue("id")

	id, err := strconv.Atoi(postID)

	if err != nil {
		ErrorHandler(w, "Bad request: ID must be integer", http.StatusBadRequest)
		return
	}
	if id < 0 {
		ErrorHandler(w, "Bad request: ID must be positive", http.StatusBadRequest)
		return
	}

	post := models.Post{}

	err = json.NewDecoder(r.Body).Decode(&post)

	if err != nil {
		ErrorHandler(w, "Bad request: invalid JSON", http.StatusBadRequest)
		return
	}

	if invalidFields := validatePost(post); len(invalidFields) != 0 {
		ErrorHandler(w, "Bad request: "+strings.Join(invalidFields, ", "), http.StatusBadRequest)
		return
	}

	if !m.IsPostOwner(r, postID) {
		ErrorHandler(w, "Forbidden", http.StatusForbidden)
		return
	}

	err = m.DB.UpdateOrCreate(&post, "id = ?", postID)

	if err != nil {
		ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
		log.Println("Error updating", postID, err)
		return
	}
}

func validatePost(p models.Post) []string {
	var errs []string

	if p.Title == "" {
		errs = append(errs, "title cannot be empty")
	} else if len(p.Title) > 128 {
		errs = append(errs, "title must be 128 characters or fewer")
	}

	if p.PostedBy <= 0 {
		errs = append(errs, "posted_by must be a positive user ID")
	}

	if p.Body == "" {
		errs = append(errs, "body cannot be empty")
	} else if len(p.Body) > 2000 {
		errs = append(errs, "body must be 2000 characters or fewer")
	}

	return errs
}
