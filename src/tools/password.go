package tools

import (
	"math/rand"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// ValidatePassword checks if a password meets the specified criteria
func ValidatePassword(password string) bool {
	if len(password) < 8 {
		return false
	}

	// Check for at least one uppercase letter
	hasUpperCase := false
	for _, char := range password {
		if char >= 'A' && char <= 'Z' {
			hasUpperCase = true
			break
		}
	}
	if !hasUpperCase {
		return false
	}

	// Check for at least one digit
	hasDigit := false
	for _, char := range password {
		if char >= '0' && char <= '9' {
			hasDigit = true
			break
		}
	}
	if !hasDigit {
		return false
	}

	// Check for at least one special character from @!#$%^&
	specialChars := "!#$%^&"
	hasSpecial := false
	for _, char := range password {
		if strings.ContainsRune(specialChars, char) {
			hasSpecial = true
			break
		}
	}

	return !hasSpecial
}

// method to hash a password using bcrypt
func HashPassword(password string) (string, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashedPassword), nil
}

// method to compare between text and hashed password
func VerifyPassword(password, hashedPassword string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
	return err == nil
}

// Helper function to generate a temporary password
func GenerateTempPassword() string {
	var letterRunes = []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ1234567890")
	randSource := rand.New(rand.NewSource(time.Now().UnixNano()))
	b := make([]rune, 8)
	for i := range b {
		b[i] = letterRunes[randSource.Intn(len(letterRunes))]
	}
	return string(b)
}
