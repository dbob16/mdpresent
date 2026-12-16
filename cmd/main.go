package main

import (
	"dbob16/mdpresent/internal/files"
	"dbob16/mdpresent/internal/mdparser"
	"dbob16/mdpresent/internal/spa"
	"embed"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
)

//go:embed all:dist
var DistFS embed.FS

func main() {
	host := flag.String("host", "127.0.0.1", "Specifies the hostname or IP to listen in on.")
	port := flag.String("port", "3000", "Specifies the port to listen in on.")
	dir := flag.String("dir", ".", "Specifies the directory to serve both md files and content files out of.")

	flag.Parse()

	ListenAddr := fmt.Sprintf("%s:%s", *host, *port)

	WebFS, err := fs.Sub(DistFS, "dist")
	if err != nil {
		log.Fatalln(err.Error())
	}

	curfiles, err := os.ReadDir(*dir)
	if err != nil {
		log.Fatalln(err.Error())
	}

	MainSrv := http.NewServeMux()

	// Local File Route
	LF := files.NewRouter(*dir)
	MainSrv.Handle("/lf/", http.StripPrefix("/lf", LF))

	// MD Parser Route
	PF := mdparser.NewRouter(*dir, WebFS)
	MainSrv.Handle("/pf/", http.StripPrefix("/pf", PF))

	// Web Route and Redirect
	MainSrv.Handle("/{$}", http.RedirectHandler("/web", http.StatusPermanentRedirect))
	SPA := spa.NewRouter(WebFS, "index.html")
	MainSrv.Handle("/web/", http.StripPrefix("/web", SPA))

	log.Printf("Listening on http://%s\r\n\r\n", ListenAddr)
	for _, entry := range curfiles {
		if !entry.IsDir() && filepath.Ext(entry.Name()) == ".md" {
			log.Printf("File %s detected: View at http://%s/web/%s/", entry.Name(), ListenAddr, entry.Name())
		}
	}
	http.ListenAndServe(ListenAddr, MainSrv)
}
