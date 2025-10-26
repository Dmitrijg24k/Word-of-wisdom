package pow

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"math/big"
)

func NewChallenge(size int) ([]byte, string, error) {
	raw := make([]byte, size)
	_, err := rand.Read(raw)
	if err != nil {
		return nil, "", err
	}

	b64 := base64.StdEncoding.EncodeToString(raw)
	return raw, b64, nil
}

func VerifySolution(challenge []byte, nonce string, difficulty int) bool {
	nonceBytes, err := hex.DecodeString(nonce)
	if err != nil {
		return false
	}

	// Combine challenge and nonce
	data := append(challenge, nonceBytes...)

	// Calculate SHA-256 hash
	hash := sha256.Sum256(data)
	hashHex := hex.EncodeToString(hash[:])

	return hasLeadingZeros(hashHex, difficulty)
}

func hasLeadingZeros(hexStr string, count int) bool {
	if count <= 0 {
		return true
	}

	data, err := hex.DecodeString(hexStr)
	if err != nil {
		return false
	}

	// Count zeros
	zeros := 0
	for _, b := range data {
		if b == 0 {
			zeros += 8
			if zeros >= count {
				return true
			}
			continue
		}

		// Check leading zeros in the first non-zero byte
		for i := 7; i >= 0; i-- {
			if b&(1<<i) == 0 {
				zeros++
			} else {
				return zeros >= count
			}
		}
		return false
	}

	return zeros >= count
}

func SolveChallenge(challenge []byte, difficulty int) (string, error) {
	nonceBytes := make([]byte, 8)
	_, err := rand.Read(nonceBytes)
	if err != nil {
		return "", err
	}

	nonce := new(big.Int).SetBytes(nonceBytes)

	for {
		nonceHex := fmt.Sprintf("%016x", nonce)

		if VerifySolution(challenge, nonceHex, difficulty) {
			return nonceHex, nil
		}

		nonce.Add(nonce, big.NewInt(1))

		maxNonce := new(big.Int)
		maxNonce.SetString("ffffffffffffffff", 16)
		if nonce.Cmp(maxNonce) > 0 {
			return "", fmt.Errorf("could not find solution within reasonable time")
		}
	}
}
