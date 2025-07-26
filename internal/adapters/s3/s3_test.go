package s3

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

// ========== 1. hexSHA256 ==========
func TestHexSHA256(t *testing.T) {
	input := []byte("hello world")
	expected := sha256.Sum256(input)
	expectedHex := hex.EncodeToString(expected[:])

	result := HexSHA256(input)
	if result != expectedHex {
		t.Errorf("Expected %s, got %s", expectedHex, result)
	}
}

// ========== 2. hmacSHA256 ==========
func TestHmacSHA256(t *testing.T) {
	key := []byte("key")
	data := "data"
	expected := hmac.New(sha256.New, key)
	expected.Write([]byte(data))
	expectedSum := expected.Sum(nil)

	result := HmacSHA256(key, data)
	if !hmac.Equal(result, expectedSum) {
		t.Errorf("HMAC result mismatch")
	}
}

// ========== 3. getSignatureKey ==========
func TestGetSignatureKey(t *testing.T) {
	key := GetSignatureKey("testSecret", "20250726", "us-east-1", "s3")
	if len(key) == 0 {
		t.Error("Signing key should not be empty")
	}
}
