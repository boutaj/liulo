package main

import (
	"slices"
	"strings"
)

func filterBadWords(sentence string) string {
	badWords := []string{"kerfuffle", "sharbert", "fornax"}

	words := strings.Split(sentence, " ")

	for i, word := range words {
		if slices.Contains(badWords, strings.ToLower(word)) {
			words[i] = "****" 
		}
	}

	return strings.Join(words, " ")
}