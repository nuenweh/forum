package forum

import (
	"io"
	"log"
	"net/http"
	"os"
	"path"
)

func ServeHTML(filename string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		f, err := os.Open(path.Join("html", filename))
		if err != nil {
			log.Printf("error serving %s: %v", filename, err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
		defer f.Close()

		w.Header().Set("Content-Type", "text/html")
		io.Copy(w, f)
	}
}
