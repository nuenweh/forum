package forum

import (
	"errors"
	"html/template"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
)

type HTTPError struct {
	ErrorCode    int
	ErrorMessage string
}

func ErrorHandler(w http.ResponseWriter, r *http.Request, msg string, code int, errs ...error) {
	if code != 404 && code < 500 {
		http.Error(w, msg, code)
		return
	}
	w.WriteHeader(code)
	tpl, err := template.ParseFiles("html/error.html")
	if err != nil {
		printError(0, msg, err)
		http.Error(w, msg, code)
		return
	}
	err = tpl.Execute(w, HTTPError{code, msg})
	if err != nil {

		printError(0, msg, err)
		http.Error(w, msg, code)
		return
	}
	if len(errs) == 0 {
		return
	}

	printError(1, msg, errs...)
}

func printError(depth int, msg string, errs ...error) {
	_, file, line, ok := runtime.Caller(depth + 1)
	if !ok {
		log.Printf("unknown location | %s | %v\n", msg, errors.Join(errs...))
		return
	}

	wd, _ := os.Getwd()
	if rel, err := filepath.Rel(wd, file); err == nil {
		file = rel
	}

	log.Printf("%s:%d | %s | %v\n", file, line, msg, errors.Join(errs...))
}
