package files

import (
	"errors"
	"log"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
)

type Router struct {
	BasePath string
}

func NewRouter(BasePath string) *Router {
	NewPath, err := filepath.Abs(BasePath)
	if err != nil {
		log.Fatalln(err.Error())
	}
	return &Router{BasePath: NewPath}
}

func (ro *Router) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ReqPath := path.Clean(r.URL.Path)
	ReqPath = strings.TrimLeft(ReqPath, "/")
	FilePath := path.Join(ro.BasePath, ReqPath)

	_, err := os.ReadFile(FilePath)
	if err != nil && errors.Is(err, os.ErrNotExist) {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	} else if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Expires", "0")
	http.ServeFile(w, r, FilePath)
}
