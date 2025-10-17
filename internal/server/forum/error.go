package forum

import (
	"errors"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
)

func ErrorHandler(w http.ResponseWriter, msg string, code int, errs ...error) {
	http.Error(w, msg, code)
	if code < 500 {
		return
	}

	_, file, line, ok := runtime.Caller(1)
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
