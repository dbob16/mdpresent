package spa

import (
	"errors"
	"io/fs"
	"net/http"
	"path"
	"strings"
)

type Router struct {
	Files fs.FS
	Index string
}

func NewRouter(FS fs.FS, index string) *Router {
	return &Router{Files: FS, Index: index}
}

func (ro *Router) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ReqPath := path.Clean(r.URL.Path)
	ReqPath = strings.TrimLeft(ReqPath, "/")
	if ReqPath == "" {
		ReqPath = path.Clean("index.html")
	}

	_, err := ro.Files.Open(ReqPath)
	if err != nil && errors.Is(err, fs.ErrNotExist) {
		http.ServeFileFS(w, r, ro.Files, ro.Index)
		return
	} else if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	http.ServeFileFS(w, r, ro.Files, ReqPath)
}
