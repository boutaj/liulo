package main

import (
	"net/http"
	"time"
	"uuid"

	"github.com/boutaj/liulo/internal/auth"
)

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	ExpiresInSeconds int `json:"expires_in_seconds"`
}

type loginResponse struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Email     string    `json:"email"`
	Token     string    `json:"token"`
}

func (cfg *apiConfig) handlerLogin(w http.ResponseWriter, r *http.Request) {
	reqBody := &loginRequest{}

	err := readJSON(r, &reqBody)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters")
		return
	}

	user, err := cfg.dbQueries.GetUserByEmail(r.Context(), reqBody.Email)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Incorrect email or password")
		return
	}

	match, err := auth.CheckPasswordHash(reqBody.Password, user.Password)
	if err != nil || match == false {
		respondWithError(w, http.StatusUnauthorized, "Incorrect email or password")
		return
	}

	expiresInSeconds := time.Duration(time.Second * 3600)
	if reqBody.ExpiresInSeconds != 0 && reqBody.ExpiresInSeconds <= 3600 {
		expiresInSeconds = time.Duration(reqBody.ExpiresInSeconds)
	}

	token, err := auth.MakeJWT(user.ID, cfg.jwtSecret, expiresInSeconds)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Incorrect email or password")
		return
	}

	response := &loginResponse{
		ID:        user.ID,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		Email:     user.Email,
		Token: token,
	}

	respondWithJSON(w, http.StatusOK, response)
}
