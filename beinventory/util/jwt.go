package util

import (
	"errors"
	"os"

	"github.com/golang-jwt/jwt/v5"
)

var SecretKey string

type AuthJwt struct {
	Id       string `json:"id"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}

func GenerateToken(claims *jwt.MapClaims) (string, error) {
	SecretKey = os.Getenv("SecretKey")
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	webtoken, err := token.SignedString([]byte(SecretKey))
	if err != nil {
		return "", err
	}
	return webtoken, nil
}

func DecodeToken(tokenStr string) (*AuthJwt, error) {
	claims := &AuthJwt{}
	token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("invalid signing method")
		}
		return []byte(os.Getenv("SecretKey")), nil
	})

	if err != nil || !token.Valid {
		return nil, errors.New("token tidak valid")
	}
	return claims, nil
}
