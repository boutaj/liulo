package main

import (
	"net/http"
	"time"
	"uuid"
)

type requestUserPayload struct {
	Email string `json:"email"`
}

type User struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Email     string    `json:"email"`
}

func (cfg *apiConfig) handlerUsers(w http.ResponseWriter, r *http.Request) {
	payload := requestUserPayload{}
	err := readJson(r, &payload)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters")
		return
	}

	user, err := cfg.dbQueries.CreateUser(r.Context(), payload.Email)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't create the user")
		return
	}

	userResponse := &User{
		ID: uuid.UUID(user.ID),
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		Email: user.Email,
	}

	respondWithJSON(w, http.StatusCreated, userResponse);
}