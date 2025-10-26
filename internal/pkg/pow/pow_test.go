package pow

import (
	"testing"
)

func TestNewChallenge(t *testing.T) {
	raw, b64, err := NewChallenge(16)
	if err != nil {
		t.Fatalf("NewChallenge() error = %v", err)
	}
	if len(raw) != 16 {
		t.Errorf("NewChallenge() raw length = %d, want 16", len(raw))
	}
	if b64 == "" {
		t.Errorf("NewChallenge() b64 is empty")
	}
}

func TestHasLeadingZeros(t *testing.T) {
	if !hasLeadingZeros("001234", 8) {
		t.Error("hasLeadingZeros should return true for 8 zeros")
	}
	if hasLeadingZeros("ff1234", 1) {
		t.Error("hasLeadingZeros should return false when no zeros")
	}
	if !hasLeadingZeros("0000abcd", 16) {
		t.Error("hasLeadingZeros should return true for 16 zeros")
	}
}

func TestVerifySolution(t *testing.T) {
	challenge := []byte("test challenge")
	_ = VerifySolution(challenge, "0000000000000000", 8)
}

func TestSolveChallenge(t *testing.T) {
	challenge := []byte("test challenge")
	difficulty := 8

	nonce, err := SolveChallenge(challenge, difficulty)
	if err != nil {
		t.Fatalf("SolveChallenge() error = %v", err)
	}

	if !VerifySolution(challenge, nonce, difficulty) {
		t.Errorf("VerifySolution failed for nonce %s", nonce)
	}
}
