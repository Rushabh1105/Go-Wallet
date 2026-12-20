package auth

import (
	"errors"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type JWTClaims struct {
	UserId string `json:"user_id"`
	Email  string `json:"email"`
	jwt.RegisteredClaims
}

func getSecretKey() []byte {
	secret := os.Getenv("JWT_SECRET")

	if secret == "" {
		return []byte("fallback-local-development-secret-key")
	}

	return []byte(secret)
}

func GenerateToken(userId string, email string, duration time.Duration) (string, error) {
	claims := &JWTClaims{
		UserId: userId,
		Email:  email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(duration)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "gowallet-monolith",
			Subject:   userId,
			ID:        userId + "-" + time.Now().Format("20060102150405"),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(getSecretKey())
}

func ValidateToken(tokenString string) (*JWTClaims, error) {
	token, err := jwt.ParseWithClaims(
		tokenString, 
		&JWTClaims{}, 
		func(t *jwt.Token) (interface{}, error) {
		// if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
		// 	return nil, 
		// }

		return getSecretKey(), nil
	})

	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*JWTClaims)

	if !ok || !token.Valid {
		return nil, errors.New("Invalid token claims")
	}

	return claims, nil
}