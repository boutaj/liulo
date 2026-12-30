package main

import (
	"database/sql"
	"net/http"
	"time"
	"uuid"

	"github.com/boutaj/liulo/internal/auth"
	"github.com/boutaj/liulo/internal/database"
)

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginResponse struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Email     string    `json:"email"`
	Token     string    `json:"token"`
	RefreshToken string `json:"refresh_token"`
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
	token, err := auth.MakeJWT(user.ID, cfg.jwtSecret, expiresInSeconds)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Incorrect email or password")
		return
	}

	params := &database.CreateRefreshTokenParams{
		Token: auth.MakeRefreshToken(),
		UserID: user.ID,
		ExpiresAt: time.Now().Add(60 * 24 * time.Hour),
		RevokedAt: sql.NullTime{},
	}

	refreshToken, err := cfg.dbQueries.CreateRefreshToken(r.Context(), *params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Internal server error")
		return
	}

	response := &loginResponse{
		ID:        user.ID,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		Email:     user.Email,
		Token: token,
		RefreshToken: refreshToken.Token,
	}

	respondWithJSON(w, http.StatusOK, response)
}


type refreshResponse struct {
	Token     string    `json:"token"`
}

func (cfg *apiConfig) handlerRefresh(w http.ResponseWriter, r *http.Request) {
	bearer, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Invalid bearer token")
		return
	}

	token, err := cfg.dbQueries.GetUserFromRefreshToken(r.Context(), bearer)
	if err != nil || token.RefreshToken.RevokedAt.Valid || token.RefreshToken.ExpiresAt.Before(time.Now())  {
		respondWithError(w, http.StatusUnauthorized, "Invalid refresh token")
		return
	}

	jwt, err := auth.MakeJWT(token.User.ID, cfg.jwtSecret, time.Second * 3600)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Internal server error")
		return
	}

	response := &refreshResponse{
		Token: jwt,
	}

	respondWithJSON(w, http.StatusOK, response)
}

func (cfg *apiConfig) handlerRevoke(w http.ResponseWriter, r *http.Request) {
	bearer, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Invalid bearer token")
		return
	}

	err = cfg.dbQueries.RevokeRefreshToken(r.Context(), bearer)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Internal server error")
		return
	}

	respondWithJSON(w, http.StatusNoContent, nil)
}