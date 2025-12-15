package utils

import "testing"

func TestHashAndCheckPIN(t *testing.T) {
	h, err := HashPIN("123456")
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if !CheckPIN(h, "123456") {
		t.Fatalf("expected pin to match")
	}
	if CheckPIN(h, "000000") {
		t.Fatalf("expected pin to not match")
	}
}
