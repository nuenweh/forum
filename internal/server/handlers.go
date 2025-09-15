package server

import "net/http"

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		ErrorHandler(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Write([]byte("FUCK YOU"))
}

func ErrorHandler(w http.ResponseWriter, error string, code int) {
	http.Error(w, error, code)
}
