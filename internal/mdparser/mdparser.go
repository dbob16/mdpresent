package mdparser

import (
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"text/template"
)

type Router struct {
	BasePath string
	BackupFS fs.FS
}

func Fragment(index int) string {
	if index == 0 {
		return "<!-- .element: class=\"fragment\" -->"
	} else {
		rtnString := fmt.Sprintf("<!-- .element: class=\"fragment\" data-fragment-index=\"%d\" -->", index)
		return rtnString
	}
}

var funcMap template.FuncMap = map[string]any{
	"fragment": Fragment,
}

func NewRouter(BasePath string, BackupFS fs.FS) *Router {
	NewPath, err := filepath.Abs(BasePath)
	if err != nil {
		log.Fatalln(err)
	}
	return &Router{NewPath, BackupFS}
}

func (ro *Router) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ReqPath := path.Clean(r.URL.Path)
	ReqPath = strings.TrimLeft(ReqPath, "/")
	FilePath := path.Join(ro.BasePath, ReqPath)

	w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Expires", "0")

	_, err := os.ReadFile(FilePath)
	if err != nil && errors.Is(err, os.ErrNotExist) {
		_, err = ro.BackupFS.Open(ReqPath)
		if err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		tmpl, err := template.New(filepath.Base(ReqPath)).Funcs(funcMap).ParseFS(ro.BackupFS, ReqPath)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		err = tmpl.Execute(w, nil)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		return
	} else if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	tmpl, err := template.New(filepath.Base(FilePath)).Funcs(funcMap).ParseFiles(FilePath)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	err = tmpl.Execute(w, nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}
