package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"sync/atomic"

	"github.com/boutaj/liulo/internal/database"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

const PORT       = "8080"
const FILEPATH 	 = "./web/templates"
const STATICPATH = "./web/static"

type apiConfig struct {
	fileServerHints atomic.Int32
	dbQueries *database.Queries
}

func main() {
	apiCfg := &apiConfig{}

	godotenv.Load()

	// Init db
	dbURL := os.Getenv("DB_URL")
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatal(err)
	}
	dbQueries := database.New(db)
	apiCfg.dbQueries = dbQueries

	mux := http.NewServeMux()

	server := &http.Server{
		Addr: ":" + PORT,
		Handler: mux,
	}

	mux.Handle("/app/", apiCfg.middlewareMetricsInc(http.StripPrefix("/app", http.FileServer(http.Dir(FILEPATH)))))

	mux.HandleFunc("GET /admin/metrics", apiCfg.handlerMetrics)
	mux.HandleFunc("POST /admin/reset", apiCfg.handlerReset)
	
	mux.HandleFunc("GET /api/healthz", handlerHealth)
	mux.HandleFunc("POST /api/users", apiCfg.handlerUsers)
	mux.HandleFunc("POST /api/lius", apiCfg.handlerLius)
	mux.HandleFunc("GET /api/lius", apiCfg.handlerGetLius)
	mux.HandleFunc("GET /api/lius/{liuID}", apiCfg.handlerGetLiu)

	// Serve static assets
	fs := http.FileServer(http.Dir(STATICPATH))
	mux.Handle("/app/assets/", apiCfg.middlewareMetricsInc(http.StripPrefix("/app/assets/", fs)))

	log.Printf("Serving files from %s on port %s\n", FILEPATH, PORT)
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}