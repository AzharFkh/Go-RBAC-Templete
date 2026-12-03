package iam

import "testing"

func TestHashAndCheckPassword(t *testing.T) {
	plain := "rahasia123"
	hashed, err := HashPassword(plain)
	if err != nil {
		t.Fatalf("expected no error hashing password, got %v", err)
	}
	if hashed == plain {
		t.Fatal("hashed password should not equal plaintext")
	}
	if !CheckPassword(hashed, plain) {
		t.Fatal("expected CheckPassword to return true for valid password")
	}
	if CheckPassword(hashed, "salah") {
		t.Fatal("expected CheckPassword to return false for invalid password")
	}
}
