package forum

import (
	"io"
	"net/http"
	"os"
	"path"
)

func ServeHTML(filename string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		f, err := os.Open(path.Join("html", filename))
		if err != nil {
			ErrorHandler(w, r, "Internal server error", http.StatusInternalServerError, err)
			return
		}
		defer f.Close()

		w.Header().Set("Content-Type", "text/html")
		_, err = io.Copy(w, f)
		if err != nil {
			ErrorHandler(w, r, "Internal server error", http.StatusInternalServerError, err)
		}
	}
}

func ServeHome(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		ErrorHandler(w, r, "Not found", http.StatusNotFound)
		return
	}
	ServeHTML("index.html")(w, r)
}
