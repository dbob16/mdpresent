package main

import (
	"dbob16/mdpresent/internal/files"
	"dbob16/mdpresent/internal/spa"
	"embed"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net/http"
)

//go:embed all:dist
var DistFS embed.FS

func main() {
	host := flag.String("host", "localhost", "Specifies the hostname or IP to listen in on.")
	port := flag.String("port", "3000", "Specifies the port to listen in on.")
	dir := flag.String("dir", "", "Specifies the directory to serve both md files and content files out of.")
	file := flag.String("file", "slides.md", "Specifies the default file to link to.")

	flag.Parse()

	ListenAddr := fmt.Sprintf("%s:%s", *host, *port)

	WebFS, err := fs.Sub(DistFS, "dist")
	if err != nil {
		log.Fatalln(err.Error())
	}

	MainSrv := http.NewServeMux()

	// Local File Route
	LF := files.NewRouter(*dir)
	MainSrv.Handle("/lf/", http.StripPrefix("/lf", LF))

	// Web Route and Redirect
	MainSrv.Handle("/{$}", http.RedirectHandler("/web", http.StatusPermanentRedirect))
	SPA := spa.NewRouter(WebFS, "index.html")
	MainSrv.Handle("/web/", http.StripPrefix("/web", SPA))

	log.Printf("Listening on http://%s\r\n\r\n", ListenAddr)
	log.Printf("You can view your presentation at: http://%s/web/%s/", ListenAddr, *file)
	http.ListenAndServe(ListenAddr, MainSrv)
}
