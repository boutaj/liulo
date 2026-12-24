package tests

import (
	"strings"
	"testing"

	"github.com/boutaj/liulo/internal/auth"
)

func TestHashingPasswordAndVerification(t *testing.T) {
	password      := "xin chào bạn"
	wrongPassword := "xin lỗi bạn"
	
	// Testing hash generation and PHC string format
	hash1, err := auth.HashPassword(password)
	if err != nil {
		t.Fatalf("expected no error hashing password, got: %v", err)
	}

	if !strings.HasPrefix(hash1, "$argon2id$v=19$") {
		t.Errorf("unexpected hash format: %s", hash1)
	}

	// Testing that random salt produces unique hashes for the same password
	hash2, err := auth.HashPassword(password)
	if err != nil {
		t.Fatalf("expected no error on second hash, got: %v", err)
	}
	if hash1 == hash2 {
		t.Error("expected two hashes of the same password to differ due to random salts")
	}

	// Testing correct password matches
	match, err := auth.CheckPasswordHash(password, hash1)
	if err != nil {
		t.Fatalf("unexpected error during verification: %v", err)
	}
	if !match {
		t.Error("expected password to match hash")
	}

	// Testing that wrong password fails
	match, err = auth.CheckPasswordHash(wrongPassword, hash1)
	if err != nil {
		t.Fatalf("unexpected error on wrong password: %v", err)
	}
	if match {
		t.Error("expected wrong password not to match hash")
	}
}