package tools

import (
	"govtech/boilerplate/config/toml"
	"time"

	"github.com/golang-jwt/jwt/v4"
)

var jwtSecret = []byte(toml.GetConfig().JwtSecret) // your jwt secret

type Claims struct {
	UserID      string   `json:"user_id"`
	Email       string   `json:"email"`
	Roles       []string `json:"roles"`
	Permissions []string `json:"permissions"`
	jwt.RegisteredClaims
}

// Generate JWT token with userID, username, and email
func GenerateToken(id, email string) (string, error) {
	expirationTime := time.Now().Add(72 * time.Hour) // Token expires in 3 days
	claims := &Claims{
		UserID:      id,
		Roles:       []string{"admin"},
		Permissions: []string{"events:read", "events:create", "events:update", "events:delete"},
		Email:       email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "dpatch_jwt",
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecret)
}

// Validate the JWT token and retrieve claims
func ValidateToken(tokenString string) (*Claims, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return jwtSecret, nil
	})

	if err != nil || !token.Valid {
		return nil, err
	}
	return claims, nil
}
