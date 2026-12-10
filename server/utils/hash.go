package utils

import (
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

const maxBcryptPasswordBytes = 72

// BcryptHash hashes password with bcrypt after enforcing bcrypt's 72-byte input limit.
func BcryptHash(password string) (string, error) {
	if len(password) > maxBcryptPasswordBytes {
		return "", fmt.Errorf("password exceeds %d bytes", maxBcryptPasswordBytes)
	}
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashed), nil
}

// BcryptCheck verifies a plaintext password against a stored bcrypt hash.
func BcryptCheck(password, hash string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}
