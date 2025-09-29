package jwt

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"huma.api/internal/configs"
	"huma.api/internal/storage/db"
)

var secretKey = []byte(configs.Config.Security.AccessTokenSecret)

func Create(user db.CoreUser) (string, error) {
	claims := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		jwt.MapClaims{
			"sub": user.ID.String(),
			"iss": configs.Config.Application.Name,
			"aud": user.Role,
			"exp": time.Now().Add(time.Hour).Unix(),
			"iat": time.Now().Unix(),
		},
	)

	tokenString, err := claims.SignedString(secretKey)
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

func Verify(tokenString string) (*jwt.Token, error) {
	token, err := jwt.Parse(
		tokenString,
		func(token *jwt.Token) (any, error) {
			return secretKey, nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Name}),
	)

	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}

	return token, nil
}
