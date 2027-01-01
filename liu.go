package main

import (
	"database/sql"
	"errors"
	"net/http"
	"time"
	"uuid"

	"github.com/boutaj/liulo/internal/auth"
	"github.com/boutaj/liulo/internal/database"
)

type createLiuRequest struct {
	Body   string    `json:"body"`
}

type createLiuResponse struct {
	ID        string    `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Body      string    `json:"body"`
	UserID    uuid.UUID `json:"user_id"`
}

func (cfg *apiConfig) handlerCreateLiu(w http.ResponseWriter, r *http.Request) {
	reqBody := &createLiuRequest{}

	err := readJSON(r, &reqBody)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters")
		return
	}

	bearer, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	userID, err := auth.ValidateJWT(bearer, cfg.jwtSecret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "you can't create a Líu, login first")
		return
	}

	cleanedLiu := struct {
		CleanedBody string    `json:"cleaned_body"`
	}{
		CleanedBody: filterBadWords(reqBody.Body),
	}

	const maxLiuLength = 140
	if len(reqBody.Body) >= maxLiuLength {
		respondWithError(w, http.StatusBadRequest, "Líu is too long")
		return
	}

	params := database.CreateLiuParams{
		Body:   cleanedLiu.CleanedBody,
		UserID: userID,
	}

	liu, err := cfg.dbQueries.CreateLiu(r.Context(), params)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Líu couldn't be created")
		return
	}

	response := &createLiuResponse{
		ID:        "urn:uuid:" + liu.ID.String(),
		CreatedAt: liu.CreatedAt,
		UpdatedAt: liu.UpdatedAt,
		Body:      liu.Body,
		UserID:    liu.UserID,
	}

	respondWithJSON(w, http.StatusCreated, response)
}

type getLiusResponseItem struct {
	ID        string    `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Body      string    `json:"body"`
	UserID    string    `json:"user_id"`
}

func (cfg *apiConfig) handlerGetLius(w http.ResponseWriter, r *http.Request) {
	lius, err := cfg.dbQueries.GetLius(r.Context())
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Líus couldn't be displayed")
		return
	}

	var response []getLiusResponseItem

	for _, liu := range lius {
		response = append(response, getLiusResponseItem{
			ID:        liu.ID.String(),
			CreatedAt: liu.CreatedAt,
			UpdatedAt: liu.UpdatedAt,
			Body:      liu.Body,
			UserID:    liu.UserID.String(),
		})
	}

	respondWithJSON(w, http.StatusOK, response)
}

type getLiuResponse struct {
	ID        string    `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Body      string    `json:"body"`
	UserID    string    `json:"user_id"`
}

func (cfg *apiConfig) handlerGetLiu(w http.ResponseWriter, r *http.Request) {
	liuID, err := uuid.Parse(r.PathValue("liuID"))
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "The ID is invalid")
		return
	}
	liu, err := cfg.dbQueries.GetLiu(r.Context(), liuID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Líu couldn't be displayed")
		return
	}

	response := &getLiuResponse{
		ID:        liu.ID.String(),
		CreatedAt: liu.CreatedAt,
		UpdatedAt: liu.UpdatedAt,
		Body:      liu.Body,
		UserID:    liu.UserID.String(),
	}

	respondWithJSON(w, http.StatusOK, response)
}

func (cfg *apiConfig) handlerDeleteLiu(w http.ResponseWriter, r *http.Request) {
	bearer, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Invalid token")
		return
	}

	userID, err := auth.ValidateJWT(bearer, cfg.jwtSecret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Invalid token")
		return
	}

	liuID, err := uuid.Parse(r.PathValue("liuID"))
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "The ID is invalid")
		return
	}

	liu, err := cfg.dbQueries.GetLiu(r.Context(), liuID)
	if err != nil {
		if errors.Is(sql.ErrNoRows, err) {
			respondWithError(w, http.StatusNotFound, "The liu was not found")
			return
		}
		respondWithError(w, http.StatusBadRequest, "Something wrong happended in the server")
		return
	}

	if liu.UserID != userID {
		respondWithError(w, http.StatusForbidden, "403 Forbidden")
		return
	}

	parameters := database.DeleteLiuParams{
		ID: liuID,
		UserID: userID,
	}

	err = cfg.dbQueries.DeleteLiu(r.Context(), parameters)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Something wrong happended in the server")
		return
	}

	respondWithJSON(w, http.StatusNoContent, nil)
}