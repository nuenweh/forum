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
	"unicode/utf8"
)

var queries = map[string]string{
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

func (m *Forum) PostIndex(w http.ResponseWriter, r *http.Request) {
	tagName := r.URL.Query().Get("tag")

	var posts []*models.Post
	var err error

	userID, auth := m.CookieToUserID(r)

	tagName = strings.TrimSpace(strings.ToLower(tagName))

	if tagName == "" {
		posts, err = models.FetchAll[*models.Post](m.DB, "WHERE parent_id IS NULL ORDER BY id DESC")
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			ErrorHandler(w, r, "Internal server error", http.StatusInternalServerError, err)
			return
		}
	} else if q, ok := queries[tagName]; ok {
		if !auth {
			ErrorHandler(w, r, "Unauthorized", http.StatusUnauthorized)
			return
		}
		rows, err := m.DB.Query(q, userID)
		if errors.Is(err, sql.ErrNoRows) {
			ErrorHandler(w, r, "No posts found", http.StatusNotFound)
			return
		}
		if err != nil {
			ErrorHandler(w, r, "Internal server error", http.StatusInternalServerError, err)
			return
		}
		defer rows.Close()

		for rows.Next() {
			var p models.Post
			ptrs := []any{&p.ID, &p.Title, &p.Body, &p.ParentID, &p.PostedBy, &p.PostedAt}
			if err := rows.Scan(ptrs...); err != nil {
				ErrorHandler(w, r, "Internal server error", http.StatusInternalServerError, err)
				return
			}
			posts = append(posts, &p)
		}
		if err := rows.Err(); err != nil {
			ErrorHandler(w, r, "Internal server error", http.StatusInternalServerError, err)
			return
		}
	} else {
		var tag models.Tag
		err = m.DB.Fetch(&tag, "name = ?", tagName)
		if errors.Is(err, sql.ErrNoRows) {
			ErrorHandler(w, r, "Tag not found", http.StatusNotFound)
			return
		}
		if err != nil {
			ErrorHandler(w, r, "Internal server error", http.StatusInternalServerError, err)
			return
		}
		postRelations, err := models.FetchAll[*models.PostTagRelation](m.DB, "where tag_id = ?", tag.ID)
		if errors.Is(err, sql.ErrNoRows) {
			ErrorHandler(w, r, "Tag not found", http.StatusNotFound)
			return
		}

		if err != nil {
			ErrorHandler(w, r, "Internal server error", http.StatusInternalServerError, err)
			return
		}
		if len(postRelations) == 0 {
			ErrorHandler(w, r, "Tag exists but no posts for it yet", http.StatusNotFound)
			return
		}
		for _, pr := range postRelations {
			var post models.Post
			err = m.DB.Fetch(&post, "id = ?", pr.PostID)
			if err != nil {
				ErrorHandler(w, r, "Internal server error", http.StatusInternalServerError, err)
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
			ErrorHandler(w, r, "Internal server error", http.StatusInternalServerError, err)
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
		ErrorHandler(w, r, "Internal server error", http.StatusInternalServerError, err)
		return
	}
}

func (m *Forum) PostShow(w http.ResponseWriter, r *http.Request) {
	postID := r.PathValue("id")
	if postID == "" {
		ErrorHandler(w, r, "Not found", http.StatusNotFound)
		return
	}

	_, err := strconv.Atoi(postID)

	if err != nil {
		ErrorHandler(w, r, "post ID must be a positive integer", http.StatusBadRequest)
		return
	}

	post := models.Post{}

	err = m.DB.Fetch(&post, "id = ?", postID)
	if errors.Is(err, sql.ErrNoRows) {
		ErrorHandler(w, r, "Not found", http.StatusNotFound)
		return
	}
	if err != nil {
		ErrorHandler(w, r, "Internal server error", http.StatusInternalServerError, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(post)
	if err != nil {
		ErrorHandler(w, r, "Internal server error", http.StatusInternalServerError, err)
		return
	}
}

func (m *Forum) PostStore(w http.ResponseWriter, r *http.Request) {
	userID, auth := m.CookieToUserID(r)
	if !auth {
		ErrorHandler(w, r, "Unathorized", http.StatusUnauthorized)
		return
	}
	post := models.Post{}
	err := json.NewDecoder(r.Body).Decode(&post)

	if err != nil {
		ErrorHandler(w, r, "Bad request: invalid json", http.StatusBadRequest)
		return
	}

	post.PostedBy = userID
	if invalidFields := validatePost(post); len(invalidFields) != 0 {
		ErrorHandler(w, r, "Bad request: "+strings.Join(invalidFields, ", "), http.StatusBadRequest)
		return
	}

	tx, err := m.DB.Begin()
	if err != nil {
		ErrorHandler(w, r, "Internal server error: failed to start transaction", http.StatusInternalServerError, err)
		return
	}

	defer tx.Rollback()

	result, err := tx.Exec("INSERT INTO posts (title, body, parent_id, posted_by) VALUES (?, ?, ?, ?)", &post.Title, &post.Body, &post.ParentID, &post.PostedBy)
	if err != nil {
		ErrorHandler(w, r, "Internal server error: failed to insert post", http.StatusInternalServerError, err)
		return
	}

	postID, err := result.LastInsertId()
	if err != nil {
		ErrorHandler(w, r, "Internal server error: failed to get last insert ID", http.StatusInternalServerError, err)
		return
	}
	post.ID = uint(postID)

	for _, tagName := range post.Tags {
		tag := models.Tag{}
		err := tx.QueryRow("SELECT id, name FROM tags WHERE name = ? COLLATE NOCASE", tagName).Scan(&tag.ID, &tag.Name)

		if errors.Is(err, sql.ErrNoRows) {
			ErrorHandler(w, r, fmt.Sprintf("No such tag: %s", tagName), http.StatusNotFound)
			return
		}
		if err != nil {
			ErrorHandler(w, r, "Internal server error: tag lookup failed", http.StatusInternalServerError, err)
			return
		}

		_, err = tx.Exec("INSERT INTO post_tags (post_id, tag_id) VALUES (?, ?) ON DUPLICATE KEY UPDATE post_id = ?, tag_id = ?", &post.ID, &tag.ID, &post.ID, &tag.ID)
		if err != nil {
			ErrorHandler(w, r, "Internal server error: failed to insert post tag mapping", http.StatusInternalServerError, err)
			return
		}
	}

	err = tx.Commit()
	if err != nil {
		ErrorHandler(w, r, "Internal server error: failed to commit transaction", http.StatusInternalServerError, err)
		return
	}

	err = json.NewEncoder(w).Encode(post)
	if err != nil {
		ErrorHandler(w, r, "Internal server error: failed to commit transaction", http.StatusInternalServerError, err)
		return
	}
}

func (m *Forum) PostDestroy(w http.ResponseWriter, r *http.Request) {
	postID := r.PathValue("id")
	id, err := strconv.Atoi(postID)

	if err != nil {
		ErrorHandler(w, r, "Bad request: ID must be integer", http.StatusBadRequest)
		return
	}
	if id < 0 {
		ErrorHandler(w, r, "Bad request: ID must be positive", http.StatusBadRequest)
		return
	}

	post := models.Post{}
	err = m.DB.Fetch(&post, "id = ?", postID)

	if errors.Is(err, sql.ErrNoRows) {
		ErrorHandler(w, r, "400", http.StatusBadRequest)
		return
	}
	if err != nil {
		ErrorHandler(w, r, "Internal server error", http.StatusInternalServerError, err)
		return
	}

	err = m.DB.Delete(&post, "id = ?", postID)
	if err != nil {
		ErrorHandler(w, r, "Internal server error", http.StatusInternalServerError, err)
		return
	}
}

func (m *Forum) PostUpdate(w http.ResponseWriter, r *http.Request) {
	postID := r.PathValue("id")

	id, err := strconv.Atoi(postID)

	if err != nil {
		ErrorHandler(w, r, "Bad request: ID must be integer", http.StatusBadRequest)
		return
	}
	if id < 0 {
		ErrorHandler(w, r, "Bad request: ID must be positive", http.StatusBadRequest)
		return
	}

	post := models.Post{}

	err = json.NewDecoder(r.Body).Decode(&post)

	if err != nil {
		ErrorHandler(w, r, "Bad request: invalid JSON", http.StatusBadRequest)
		return
	}

	if invalidFields := validatePost(post); len(invalidFields) != 0 {
		ErrorHandler(w, r, "Bad request: "+strings.Join(invalidFields, ", "), http.StatusBadRequest)
		return
	}

	err = m.DB.UpdateOrCreate(&post, "id = ?", postID)

	if err != nil {
		ErrorHandler(w, r, "Internal server error", http.StatusInternalServerError, err)
		return
	}
}

func validatePost(p models.Post) []string {
	var errs []string

	if p.Title == "" {
		errs = append(errs, "title cannot be empty")
	} else if utf8.RuneCountInString(p.Title) > maxPostTitleLength {
		errs = append(errs, fmt.Sprintln("title must be", maxPostTitleLength, "characters or fewer"))
	}

	if p.PostedBy <= 0 {
		errs = append(errs, "posted_by must be a positive user ID")
	}

	if p.Body == "" {
		errs = append(errs, "body cannot be empty")
	} else if utf8.RuneCountInString(p.Body) > maxPostBodyLength {
		errs = append(errs, fmt.Sprintln("body must be", maxPostBodyLength, "characters or fewer"))
	}

	if len(p.Tags) == 0 {
		errs = append(errs, "you must choose at least one tag")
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

const maxPostTitleLength = 128
const maxPostBodyLength = 2048
