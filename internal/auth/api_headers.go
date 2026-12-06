package auth

import (
	"errors"
	"net/http"
	"strings"
)

var ErrInvalidAuthHeader = errors.New("authorization header invalid")

func GetApiKey(headers http.Header) (string, error) {
	// header format = Authorization: ApiKey THE_KEY_HERE
	authValue := headers.Get("Authorization")
	apiKey := strings.Fields(authValue)
	if len(apiKey) != 2 || apiKey[0] != "ApiKey" {
		return "", ErrInvalidAuthHeader
	}
	return apiKey[1], nil
}

func GetBearerToken(headers http.Header) (string, error) {
	// header format = Authorization: Bearer TOKEN_STRING_HERE
	authValue := headers.Get("Authorization")
	tokenStrings := strings.Fields(authValue)
	if len(tokenStrings) != 2 || tokenStrings[0] != "Bearer" {
		return "", ErrInvalidAuthHeader
	}
	return tokenStrings[1], nil
}
