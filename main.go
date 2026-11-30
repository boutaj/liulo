package main

import (
	"fmt"
	"log"
	"net/http"
)

const PORT       = "8080"
const FILEPATH 	 = "./web/templates"
const STATICPATH = "./web/static"

func main() {
	mux := http.NewServeMux()

	server := &http.Server{
		Addr: ":" + PORT,
		Handler: mux,
	}

	mux.Handle("/app", http.StripPrefix("/app", http.FileServer(http.Dir(FILEPATH))))
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(200)
		fmt.Fprintf(w, "OK\n")
	})

	// Serve static assets
	fs := http.FileServer(http.Dir(STATICPATH))
	mux.Handle("/app/assets/", http.StripPrefix("/app/assets/", fs))

	log.Printf("Serving files from %s on port %s\n", FILEPATH, PORT)
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}