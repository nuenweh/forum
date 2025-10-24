package forum

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"forum/internal/models"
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

	userID, auth := m.IsAuthorized(r)

	tagName = strings.ToLower(tagName)

	queries := map[string]string{
		"my": `SELECT * FROM posts WHERE parent_id IS NULL AND posted_by = ? ORDER BY id DESC`,
		"liked": `
			SELECT posts.*
			FROM posts
			JOIN post_reactions ON posts.id = post_reactions.post_id
			WHERE post_reactions.user_id = ? AND post_reactions.is_dislike = 0 AND posts.parent_id IS NULL
			ORDER BY id DESC`,
		"disliked": `
			SELECT posts.*
			FROM posts
			JOIN post_reactions ON posts.id = post_reactions.post_id
			WHERE post_reactions.user_id = ? AND post_reactions.is_dislike = 1 AND posts.parent_id IS NULL
			ORDER BY id DESC`,
	}

	if tagName == "" {
		posts, err = models.FetchAll[*models.Post](m.DB, "WHERE parent_id IS NULL ORDER BY id DESC")
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			ErrorHandler(w, "Internal server error", http.StatusInternalServerError, err)
			return
		}
	} else if q, ok := queries[tagName]; ok {
		fmt.Println("Query is in the map")
		if !auth {
			ErrorHandler(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		rows, err := m.DB.Query(q, userID)
		if errors.Is(err, sql.ErrNoRows) {
			ErrorHandler(w, "No posts found", http.StatusNotFound)
			return
		}
		if err != nil {
			ErrorHandler(w, "Internal server error", http.StatusInternalServerError, err)
			return
		}
		defer rows.Close()

		for rows.Next() {
			var p models.Post
			ptrs := []any{&p.ID, &p.Title, &p.Body, &p.ParentID, &p.PostedBy, &p.PostedAt}
			if err := rows.Scan(ptrs...); err != nil {
				ErrorHandler(w, "Internal server error", http.StatusInternalServerError, err)
				return
			}
			posts = append(posts, &p)
		}
		if err := rows.Err(); err != nil {
			ErrorHandler(w, "Internal server error", http.StatusInternalServerError, err)
			return
		}
		fmt.Println("Beginning debug print")
		for _, p := range posts {
			fmt.Printf("%#v\n", *p)
		}
	} else {
		var tag models.Tag
		err = m.DB.Fetch(&tag, "name = ?", tagName)
		if errors.Is(err, sql.ErrNoRows) {
			ErrorHandler(w, "Tag not found", http.StatusNotFound)
			return
		}
		if err != nil {
			ErrorHandler(w, "Internal server error", http.StatusInternalServerError, err)
			return
		}
		postRelations, err := models.FetchAll[*models.PostTagRelation](m.DB, "where tag_id = ?", tag.ID)
		if errors.Is(err, sql.ErrNoRows) {
			ErrorHandler(w, "Tag not found", http.StatusNotFound)
			return
		}
		if err != nil {
			ErrorHandler(w, "Internal server error", http.StatusInternalServerError, err)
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
				ErrorHandler(w, "Internal server error", http.StatusInternalServerError, err)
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
			ErrorHandler(w, "Internal server error", http.StatusInternalServerError, err)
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
		ErrorHandler(w, "Internal server error", http.StatusInternalServerError, err)
		return
	}
}

func (m *Forum) PostShow(w http.ResponseWriter, r *http.Request) {
	postID := r.PathValue("id")
	if postID == "" {
		ErrorHandler(w, "Not found", http.StatusNotFound)
		return
	}

	_, err := strconv.Atoi(postID)

	if err != nil {
		ErrorHandler(w, "post ID must be a positive integer", http.StatusBadRequest)
		return
	}

	post := models.Post{}

	err = m.DB.Fetch(&post, "id = ?", postID)
	if errors.Is(err, sql.ErrNoRows) {
		ErrorHandler(w, "Not found", http.StatusNotFound)
		return
	}
	if err != nil {
		ErrorHandler(w, "Internal server error", http.StatusInternalServerError, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(post)
	if err != nil {
		ErrorHandler(w, "Internal server error", http.StatusInternalServerError, err)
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
	if invalidFields := validatePost(post); len(invalidFields) != 0 {
		ErrorHandler(w, "Bad request: "+strings.Join(invalidFields, ", "), http.StatusBadRequest)
		return
	}

	tx, err := m.DB.Begin()
	if err != nil {
		ErrorHandler(w, "Internal server error: failed to start transaction", http.StatusInternalServerError, err)
		return
	}

	defer tx.Rollback()

	result, err := tx.Exec("INSERT INTO posts (title, body, parent_id, posted_by) VALUES (?, ?, ?, ?)", &post.Title, &post.Body, &post.ParentID, &post.PostedBy)
	if err != nil {
		ErrorHandler(w, "Internal server error: failed to insert post", http.StatusInternalServerError, err)
		return
	}

	postID, err := result.LastInsertId()
	if err != nil {
		ErrorHandler(w, "Internal server error: failed to get last insert ID", http.StatusInternalServerError, err)
		return
	}
	post.ID = uint(postID)

	for _, tagName := range post.Tags {
		tag := models.Tag{}
		err := tx.QueryRow("SELECT id, name FROM tags WHERE name = ? COLLATE NOCASE", tagName).Scan(&tag.ID, &tag.Name)

		if errors.Is(err, sql.ErrNoRows) {
			ErrorHandler(w, fmt.Sprintf("No such tag: %s", tagName), http.StatusNotFound)
			return
		}
		if err != nil {
			ErrorHandler(w, "Internal server error: tag lookup failed", http.StatusInternalServerError, err)
			return
		}

		_, err = tx.Exec("INSERT INTO post_tags (post_id, tag_id) VALUES (?, ?)", &post.ID, &tag.ID)
		if err != nil {
			ErrorHandler(w, "Internal server error: failed to insert post tag mapping", http.StatusInternalServerError, err)
			return
		}
	}

	err = tx.Commit()
	if err != nil {
		ErrorHandler(w, "Internal server error: failed to commit transaction", http.StatusInternalServerError, err)
		return
	}

	err = json.NewEncoder(w).Encode(post)
	if err != nil {
		ErrorHandler(w, "Internal server error: failed to commit transaction", http.StatusInternalServerError, err)
		return
	}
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
		ErrorHandler(w, "Internal server error", http.StatusInternalServerError, err)
		return
	}

	err = m.DB.Delete(&post, "id = ?", postID)
	if err != nil {
		ErrorHandler(w, "Internal server error", http.StatusInternalServerError, err)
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
		ErrorHandler(w, "Internal server error", http.StatusInternalServerError, err)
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

loop:
	for _, tag := range p.Tags {
		switch tag {
		case "my", "all", "liked", "disliked":
			errs = append(errs, fmt.Sprintf(`"%s" is not a valid tag`, tag))
			break loop
		}
	}

	return errs
}
