package main

import "net/http"

type requestValidatePayload struct {
	Body string `json:"body"`
}

func handlerValidate(w http.ResponseWriter, r *http.Request) {
	payload := &requestValidatePayload{}
	err := readJson(r, &payload)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters")
		return
	}

	validPayload := struct {
		CleanedBody string `json:"cleaned_body"`
	}{
		CleanedBody: filterBadWords(payload.Body),
	}

	const maxLiuLength = 140
	if len(payload.Body) >= maxLiuLength {
		respondWithError(w, http.StatusBadRequest, "Líu is too long")
	} else {
		respondWithJSON(w, http.StatusOK, validPayload)
	}
}
