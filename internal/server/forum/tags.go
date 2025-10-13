package forum

import (
	"encoding/json"
	"forum/internal/models"
	"net/http"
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
