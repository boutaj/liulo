package main

import (
	"log"
	"net/http"
	"sync/atomic"
)

const PORT       = "8080"
const FILEPATH 	 = "./web/templates"
const STATICPATH = "./web/static"

type apiConfig struct {
	fileServerHints atomic.Int32
}

func main() {
	mux := http.NewServeMux()
	apiCfg := &apiConfig{}

	server := &http.Server{
		Addr: ":" + PORT,
		Handler: mux,
	}

	mux.Handle("/app/", apiCfg.middlewareMetricsInc(http.StripPrefix("/app", http.FileServer(http.Dir(FILEPATH)))))

	mux.HandleFunc("GET /admin/metrics", apiCfg.handlerMetrics)
	mux.HandleFunc("POST /admin/reset", apiCfg.handlerReset)
	
	mux.HandleFunc("GET /api/healthz", handlerHealth)
	mux.HandleFunc("POST /api/validate_liu", handlerValidate)

	// Serve static assets
	fs := http.FileServer(http.Dir(STATICPATH))
	mux.Handle("/app/assets/", apiCfg.middlewareMetricsInc(http.StripPrefix("/app/assets/", fs)))

	log.Printf("Serving files from %s on port %s\n", FILEPATH, PORT)
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}