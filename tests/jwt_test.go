package tests

import (
	"errors"
	"testing"
	"time"
	"uuid"

	"github.com/boutaj/liulo/internal/auth"
	"github.com/golang-jwt/jwt/v5"
)

func TestMakeJWT(t *testing.T) {
	userID := uuid.New()
	const secret = "jwt-test-secret"
	const lifetime = time.Hour
	before := time.Now().Truncate(time.Second)

	tokenString, err := auth.MakeJWT(userID, secret, lifetime)
	if err != nil {
		t.Fatalf("MakeJWT: %v", err)
	}
	after := time.Now().Truncate(time.Second)

	claims := &jwt.RegisteredClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(*jwt.Token) (any, error) {
		return []byte(secret), nil
	}, jwt.WithValidMethods([]string{"HS256"}))
	if err != nil {
		t.Fatalf("verify generated token: %v", err)
	}
	if !token.Valid {
		t.Fatal("generated token is invalid")
	}
	if claims.Subject != userID.String() {
		t.Errorf("subject = %q, want %q", claims.Subject, userID.String())
	}
	if claims.Issuer != "liulu-access" {
		t.Errorf("issuer = %q, want liulu-access", claims.Issuer)
	}
	if claims.IssuedAt == nil || claims.ExpiresAt == nil {
		t.Fatal("issued-at and expiration claims must both be present")
	}
	if claims.IssuedAt.Time.Before(before) || claims.IssuedAt.Time.After(after) {
		t.Errorf("issued-at = %v, want between %v and %v", claims.IssuedAt.Time, before, after)
	}
	if claims.ExpiresAt.Time.Before(before.Add(lifetime)) || claims.ExpiresAt.Time.After(after.Add(lifetime)) {
		t.Errorf("expiration = %v, want between %v and %v", claims.ExpiresAt.Time, before.Add(lifetime), after.Add(lifetime))
	}
}

func TestValidateJWTRoundTrip(t *testing.T) {
	userID := uuid.New()
	const secret = "jwt-test-secret"
	tokenString, err := auth.MakeJWT(userID, secret, time.Hour)
	if err != nil {
		t.Fatalf("MakeJWT: %v", err)
	}
	got, err := auth.ValidateJWT(tokenString, secret)
	if err != nil {
		t.Fatalf("ValidateJWT: %v", err)
	}
	if got != userID {
		t.Errorf("user ID = %v, want %v", got, userID)
	}
}

func TestValidateJWTRejectsInvalidTokens(t *testing.T) {
	const secret = "jwt-test-secret"
	userID := uuid.New()
	claims := jwt.RegisteredClaims{
		Issuer:    "liulu-access",
		Subject:   userID.String(),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	}
	sign := func(method jwt.SigningMethod, c jwt.RegisteredClaims, key any) string {
		t.Helper()
		tokenString, err := jwt.NewWithClaims(method, c).SignedString(key)
		if err != nil {
			t.Fatalf("sign test token: %v", err)
		}
		return tokenString
	}
	expired := claims
	expired.ExpiresAt = jwt.NewNumericDate(time.Now().Add(-time.Hour))
	future := claims
	future.NotBefore = jwt.NewNumericDate(time.Now().Add(time.Hour))
	invalidSubject := claims
	invalidSubject.Subject = "not-a-uuid"
	missingSubject := claims
	missingSubject.Subject = ""

	tests := []struct {
		name  string
		token string
		cause error
	}{
		{name: "empty token", token: "", cause: jwt.ErrTokenMalformed},
		{name: "malformed token", token: "not.a.jwt", cause: jwt.ErrTokenMalformed},
		{name: "wrong secret", token: sign(jwt.SigningMethodHS256, claims, []byte("other-secret")), cause: jwt.ErrTokenSignatureInvalid},
		{name: "expired token", token: sign(jwt.SigningMethodHS256, expired, []byte(secret)), cause: jwt.ErrTokenExpired},
		{name: "not valid yet", token: sign(jwt.SigningMethodHS256, future, []byte(secret)), cause: jwt.ErrTokenNotValidYet},
		{name: "invalid subject", token: sign(jwt.SigningMethodHS256, invalidSubject, []byte(secret))},
		{name: "missing subject", token: sign(jwt.SigningMethodHS256, missingSubject, []byte(secret))},
		{name: "unsigned token", token: sign(jwt.SigningMethodNone, claims, jwt.UnsafeAllowNoneSignatureType)},
		{name: "unexpected HS512 algorithm", token: sign(jwt.SigningMethodHS512, claims, []byte(secret)), cause: jwt.ErrTokenSignatureInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := auth.ValidateJWT(tt.token, secret)
			if err == nil {
				t.Fatalf("expected rejection, got user ID %v", got)
			}
			if got != (uuid.UUID{}) {
				t.Errorf("user ID on error = %v, want zero UUID", got)
			}
			if tt.cause != nil && !errors.Is(err, tt.cause) {
				t.Errorf("error = %v, want cause %v", err, tt.cause)
			}
		})
	}
}
