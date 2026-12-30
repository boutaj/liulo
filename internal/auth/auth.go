package auth

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
)

func GetBearerToken(headers http.Header) (string, error) {
	authHeader := headers.Get("Authorization")
	if authHeader == "" {
		return "", errors.New("Authorization header is unset")
	}

	bearer := strings.Split(authHeader, " ")
	if len(bearer) != 2 {
		return "", errors.New("Authorization header is malformed")
	}

	return bearer[1], nil
}

func MakeRefreshToken() string {
	random := make([]byte, 32)
	rand.Read(random)

	return hex.EncodeToString(random)
}