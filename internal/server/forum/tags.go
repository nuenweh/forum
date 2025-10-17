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

func (f *Forum) TagsIndex(w http.ResponseWriter, r *http.Request) {
	tags, err := models.FetchAll[*models.Tag](f.DB, "")
	if err != nil {
		ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	err = json.NewEncoder(w).Encode(tags)
	if err != nil {
		ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
		return
	}
}

func (f *Forum) PostTagsIndex(w http.ResponseWriter, r *http.Request) {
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
	err = f.DB.Fetch(&post, "id = "+postID)

	if errors.Is(err, sql.ErrNoRows) {
		ErrorHandler(w, "400", http.StatusBadRequest)
		return
	}
	if err != nil {
		ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
		log.Println("Error fetching post:", err)
		return
	}

	tagIDs, err := models.FetchAll[*models.PostTagRelation](f.DB, "where post_id = ?", postID)
	if err != nil {
		ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
		log.Println("Error fetching post tags:", err)
		return
	}

	tags := make([]*models.Tag, 0, len(tagIDs))
	for _, tagID := range tagIDs {
		tag := models.Tag{}
		err = f.DB.Fetch(&tag, "id = "+strconv.Itoa(int(tagID.TagID)))
		if err != nil {
			ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
			log.Println("Error fetching tag for post:", err)
			return
		}
		tags = append(tags, &tag)
	}

	err = json.NewEncoder(w).Encode(tags)
	if err != nil {
		ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
		return
	}

}
