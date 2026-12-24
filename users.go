package main

import (
	"net/http"
	"time"
	"uuid"

	"github.com/boutaj/liulo/internal/auth"
	"github.com/boutaj/liulo/internal/database"
)

type createUserRequest struct {
	Email string `json:"email"`
	Password string `json:"password"`
}

type createUserResponse struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Email     string    `json:"email"`
}

func (cfg *apiConfig) handlerCreateUser(w http.ResponseWriter, r *http.Request) {
	reqBody := createUserRequest{}
	err := readJSON(r, &reqBody)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters")
		return
	}

	hashedPassword, err := auth.HashPassword(reqBody.Password)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "401 Unauthorized")
		return
	}

	params := database.CreateUserParams{
		Email: reqBody.Email,
		Password: hashedPassword,
	}

	user, err := cfg.dbQueries.CreateUser(r.Context(), params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't create the user")
		return
	}

	response := &createUserResponse{
		ID:        uuid.UUID(user.ID),
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		Email:     user.Email,
	}

	respondWithJSON(w, http.StatusCreated, response)
}
