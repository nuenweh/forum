package server

import "net/http"

func Start(address string) error {
	mux := http.NewServeMux()
	mux.HandleFunc("/", HomeHandler)
	srv := http.Server{
		Addr:    address,
		Handler: mux,
	}
	return srv.ListenAndServe()
}
