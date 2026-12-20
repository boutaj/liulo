package main

import (
	"net/http"
	"time"

	"github.com/boutaj/liulo/internal/database"
	"github.com/google/uuid"
)

type createLiuRequest struct {
	Body   string    `json:"body"`
	UserID uuid.UUID `json:"user_id"`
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

	cleanedLiu := struct {
		CleanedBody string    `json:"cleaned_body"`
		UserID      uuid.UUID `json:"user_id"`
	}{
		CleanedBody: filterBadWords(reqBody.Body),
		UserID:      reqBody.UserID,
	}

	const maxLiuLength = 140
	if len(reqBody.Body) >= maxLiuLength {
		respondWithError(w, http.StatusBadRequest, "Líu is too long")
		return
	}

	params := database.CreateLiuParams{
		Body:   cleanedLiu.CleanedBody,
		UserID: cleanedLiu.UserID,
	}

	liu, err := cfg.dbQueries.CreateLiu(r.Context(), params)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Líu couldn't be created")
		return
	}

	response := &createLiuResponse{
		ID:        liu.ID.URN(),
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
