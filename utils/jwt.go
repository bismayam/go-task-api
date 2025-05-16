package utils

import (
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var JWTSecretKey = []byte("my_secret_key")

func GenerateToken(userID uint) (string, error) {
	claims := &jwt.RegisteredClaims{
		Subject:   strconv.Itoa(int(userID)),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(JWTSecretKey)
}
