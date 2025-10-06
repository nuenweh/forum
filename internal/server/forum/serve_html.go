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
			ErrorHandler(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
		defer f.Close()

		w.Header().Set("Content-Type", "text/html")
		_, err = io.Copy(w, f)
		if err != nil {
			log.Printf("error serving %s: %v", filename, err)
			ErrorHandler(w, "Internal server error", http.StatusInternalServerError)
		}
	}
}

func ServeHome(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		ErrorHandler(w, "Not found", http.StatusNotFound)
		return
	}
	ServeHTML("index.html")(w, r)
}
