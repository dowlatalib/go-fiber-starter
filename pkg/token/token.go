package token

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
)

// Manager handles token generation and hashing (Laravel Sanctum-like)
type Manager struct{}

// NewManager creates a new token manager
func NewManager() *Manager {
	return &Manager{}
}

// GenerateTokenWithID generates a new random token with given ID
// Returns: plainToken (to give to user), hashedToken (to store in DB)
// Format: {id}|{randomString} exactly like Laravel Sanctum
func (m *Manager) GenerateTokenWithID(tokenID int64) (plainToken string, hashedToken string, err error) {
	// Generate 40 random bytes
	randomBytes := make([]byte, 40)
	if _, err := rand.Read(randomBytes); err != nil {
		return "", "", fmt.Errorf("failed to generate random bytes: %w", err)
	}

	// Encode to base64 and clean up
	randomString := base64.URLEncoding.EncodeToString(randomBytes)
	randomString = strings.TrimRight(randomString, "=") // Remove padding

	// Create plain token in format: {id}|{randomString}
	plainToken = fmt.Sprintf("%d|%s", tokenID, randomString)

	// Hash the plain token for storage
	hashedToken = m.HashToken(plainToken)

	return plainToken, hashedToken, nil
}

// GenerateRandomPart generates only the random part of the token
// This is used before we have the token ID from database
func (m *Manager) GenerateRandomPart() (string, error) {
	randomBytes := make([]byte, 40)
	if _, err := rand.Read(randomBytes); err != nil {
		return "", fmt.Errorf("failed to generate random bytes: %w", err)
	}

	randomString := base64.URLEncoding.EncodeToString(randomBytes)
	randomString = strings.TrimRight(randomString, "=")

	return randomString, nil
}

// CreatePlainToken creates the plain token from ID and random part
func (m *Manager) CreatePlainToken(tokenID int64, randomPart string) string {
	return fmt.Sprintf("%d|%s", tokenID, randomPart)
}

// HashToken creates a SHA256 hash of the token
func (m *Manager) HashToken(plainToken string) string {
	hash := sha256.Sum256([]byte(plainToken))
	return hex.EncodeToString(hash[:])
}

// ParseToken extracts the token ID from a plain token
// Returns the ID part of the token (before the |)
func (m *Manager) ParseToken(plainToken string) (int64, string, error) {
	parts := strings.SplitN(plainToken, "|", 2)
	if len(parts) != 2 {
		return 0, "", fmt.Errorf("invalid token format")
	}

	id, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return 0, "", fmt.Errorf("invalid token ID: %w", err)
	}

	return id, parts[1], nil
}

// ValidateTokenFormat checks if a token has the correct format
func (m *Manager) ValidateTokenFormat(plainToken string) bool {
	parts := strings.SplitN(plainToken, "|", 2)
	if len(parts) != 2 {
		return false
	}

	_, err := strconv.ParseInt(parts[0], 10, 64)
	return err == nil && len(parts[1]) > 0
}

// GenerateSimpleToken generates a simple random token without ID prefix
// Useful for password reset tokens, email verification, etc.
func (m *Manager) GenerateSimpleToken(length int) (string, error) {
	if length <= 0 {
		length = 32
	}

	randomBytes := make([]byte, length)
	if _, err := rand.Read(randomBytes); err != nil {
		return "", fmt.Errorf("failed to generate random bytes: %w", err)
	}

	return base64.URLEncoding.EncodeToString(randomBytes), nil
}

// CompareTokens securely compares two tokens
func (m *Manager) CompareTokens(plainToken, hashedToken string) bool {
	computedHash := m.HashToken(plainToken)
	return computedHash == hashedToken
}
