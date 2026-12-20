package main

import (
	"net/http"
	"time"

	"github.com/boutaj/liulo/internal/database"
	"github.com/google/uuid"
)

type requestLiuPayload struct {
	Body   string    `json:"body"`
	UserId uuid.UUID `json:"user_id"`
}

type responseLiuPayload struct {
	ID        string    `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Body      string    `json:"body"`
	UserID    uuid.UUID `json:"user_id"`
}

func (cfg *apiConfig) handlerLius(w http.ResponseWriter, r *http.Request) {
	payload := &requestLiuPayload{}

	err := readJson(r, &payload)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters")
		return
	}

	validPayload := struct {
		CleanedBody string    `json:"cleaned_body"`
		UserId      uuid.UUID `json:"user_id"`
	}{
		CleanedBody: filterBadWords(payload.Body),
		UserId:      payload.UserId,
	}

	const maxLiuLength = 140
	if len(payload.Body) >= maxLiuLength {
		respondWithError(w, http.StatusBadRequest, "Líu is too long")
		return
	}

	params := database.CreateLiuParams{
		Body:   validPayload.CleanedBody,
		UserID: validPayload.UserId,
	}

	lius, err := cfg.dbQueries.CreateLiu(r.Context(), params)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Líu couldn't be created")
		return
	}

	responsePayload := &responseLiuPayload{
		ID:        lius.ID.URN(),
		CreatedAt: lius.CreatedAt,
		UpdatedAt: lius.UpdatedAt,
		Body:      lius.Body,
		UserID:    lius.UserID,
	}

	respondWithJSON(w, http.StatusCreated, responsePayload)
}

type responseLiusPayload struct {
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

	var payload []responseLiusPayload

	for _, liu := range lius {
		payload = append(payload, responseLiusPayload{
			ID:        liu.ID.String(),
			CreatedAt: liu.CreatedAt,
			UpdatedAt: liu.UpdatedAt,
			Body:      liu.Body,
			UserID:    liu.UserID.String(),
		})
	}

	respondWithJSON(w, http.StatusOK, payload)
}

type responseGetLiuPayload struct {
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

	payload := &responseGetLiuPayload{
		ID: liu.ID.String(),
		CreatedAt: liu.CreatedAt,
		UpdatedAt: liu.UpdatedAt,
		Body: liu.Body,
		UserID: liu.UserID.String(),
	}

	respondWithJSON(w, http.StatusOK, payload)
}