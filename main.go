package main

import (
	"log"
	"net/http"
)

const PORT = "8080"
const FILEPATH = "./templates"

func main() {
	mux := http.NewServeMux()

	server := &http.Server{
		Addr: ":" + PORT,
		Handler: mux,
	}

	mux.Handle("/", http.FileServer(http.Dir(FILEPATH)))

	log.Printf("Serving files from %s on port %s\n", FILEPATH, PORT)
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}