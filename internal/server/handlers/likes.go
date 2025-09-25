package handlers

import "net/http"

func Reaction(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		likeDislike(w, r)
	}
}

func likeDislike(w http.ResponseWriter, r *http.Request) {

}
