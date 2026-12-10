package main

import (
	"net/http"
	"os"
)

func (cfg *apiConfig) handlerReset(w http.ResponseWriter, r *http.Request) {
	env := os.Getenv("PLATFORM")
	if env == "dev" {
		if err := cfg.dbQueries.DeleteUsers(r.Context()); err != nil {
			respondWithError(w, http.StatusBadRequest, "Bad request")
			return
		}
		w.WriteHeader(http.StatusOK)
	} else {
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte("403 Forbidden"))
	}		
}
