package auth

import (
	"errors"
	"fmt"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"net/http"
	"strings"
	"time"
)

var ErrInvalidAuthHeader = errors.New("authorization header invalid")

func MakeJWT(userID uuid.UUID, tokenSecret string, expiresIn time.Duration) (string, error) {
	// create json web token
	registeredClaims := jwt.RegisteredClaims{
		Issuer:    "chirpy-access",
		IssuedAt:  jwt.NewNumericDate(time.Now().UTC()),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(expiresIn)),
		Subject:   userID.String(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, registeredClaims)
	// sign token with secret key
	signedString, err := token.SignedString([]byte(tokenSecret))
	if err != nil {
		return "", fmt.Errorf("error signing token: %w", err)
	}

	return signedString, nil
}

func ValidateJWT(tokenString, tokenSecret string) (uuid.UUID, error) {
	token, err := jwt.ParseWithClaims(tokenString, &jwt.RegisteredClaims{}, func(token *jwt.Token) (any, error) {
		return []byte(tokenSecret), nil
	},
		jwt.WithLeeway(5*time.Second))
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("error parsing claims: %w", err)
	}

	claims, ok := token.Claims.(*jwt.RegisteredClaims)
	if !ok {
		return uuid.UUID{}, errors.New("unknown claims type, cannot proceed")
	}

	usersID, err := uuid.Parse(claims.Subject)
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("error parsing jwt uuid: %w", err)
	}
	return usersID, nil
}

func GetBearerToken(headers http.Header) (string, error) {
	authValue := headers.Get("Authorization")
	tokenStrings := strings.Fields(authValue)

	if len(tokenStrings) != 2 || tokenStrings[0] != "Bearer" {
		return "", ErrInvalidAuthHeader
	}

	return tokenStrings[1], nil
}
