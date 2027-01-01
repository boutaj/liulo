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

const port = "8080"
const templatesDir = "./web/templates"
const staticDir = "./web/static"

type apiConfig struct {
	fileServerHits atomic.Int32
	dbQueries     *database.Queries
	jwtSecret      string
}

func main() {
	apiCfg := &apiConfig{}

	godotenv.Load()

	apiCfg.jwtSecret = os.Getenv("JWT_SECRET")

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
		Addr:    ":" + port,
		Handler: mux,
	}

	mux.Handle("/app/", apiCfg.middlewareMetricsInc(http.StripPrefix("/app", http.FileServer(http.Dir(templatesDir)))))

	mux.HandleFunc("GET /admin/metrics", apiCfg.handlerMetrics)
	mux.HandleFunc("POST /admin/reset", apiCfg.handlerReset)

	mux.HandleFunc("GET /api/healthz", handlerHealth)
	mux.HandleFunc("POST /api/users", apiCfg.handlerCreateUser)
	mux.HandleFunc("PUT /api/users", apiCfg.handlerUpdateUser)
	
	mux.HandleFunc("POST /api/lius", apiCfg.handlerCreateLiu)
	mux.HandleFunc("GET /api/lius", apiCfg.handlerGetLius)
	mux.HandleFunc("GET /api/lius/{liuID}", apiCfg.handlerGetLiu)
	mux.HandleFunc("DELETE /api/lius/{liuID}", apiCfg.handlerDeleteLiu)
	
	mux.HandleFunc("POST /api/login", apiCfg.handlerLogin)
	mux.HandleFunc("POST /api/refresh", apiCfg.handlerRefresh)
	mux.HandleFunc("POST /api/revoke", apiCfg.handlerRevoke)

	// Serve static assets
	fs := http.FileServer(http.Dir(staticDir))
	mux.Handle("/app/assets/", apiCfg.middlewareMetricsInc(http.StripPrefix("/app/assets/", fs)))

	log.Printf("Serving files from %s on port %s\n", templatesDir, port)
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
