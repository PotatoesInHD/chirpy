package auth

import (
	"errors"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func TestJWT(t *testing.T) {
	t.Run("test jwt userId match", func(t *testing.T) {
		userID, err := uuid.Parse("357fa79d-5346-4c2e-b7d2-23fe0a240528")
		if err != nil {
			t.Fatalf("%v", err.Error())
		}

		tokenString, err := MakeJWT(userID, "test-secret", 5*time.Second)
		if err != nil {
			t.Fatalf("%v", err.Error())
		}

		expectedID, err := ValidateJWT(tokenString, "test-secret")
		if err != nil {
			t.Fatalf("%v", err.Error())
		}
		if expectedID != userID {
			t.Errorf("Expected: %v Got: %v", expectedID, false)
		}
	})

	t.Run("test bad secret and fails invalid signature", func(t *testing.T) {
		userID, err := uuid.Parse("357fa79d-5346-4c2e-b7d2-23fe0a240528")
		if err != nil {
			t.Fatalf("%v", err.Error())
		}

		tokenString, err := MakeJWT(userID, "test-bad-secret", 5*time.Second)
		if err != nil {
			t.Fatalf("%v", err.Error())
		}

		_, err = ValidateJWT(tokenString, "test-secret")
		if err == nil {
			t.Fatal("error == nil, should fail for invalid signature")
		}
		if !errors.Is(err, jwt.ErrTokenSignatureInvalid) {
			t.Errorf("Expected signature error, Got: %v", err)
		}
	})

	t.Run("test bad tokenstring gives malform error", func(t *testing.T) {
		userID, err := uuid.Parse("357fa79d-5346-4c2e-b7d2-23fe0a240528")
		if err != nil {
			t.Fatalf("%v", err.Error())
		}

		_, err = MakeJWT(userID, "test-secret", 5*time.Second)
		if err != nil {
			t.Fatalf("%v", err.Error())
		}

		_, err = ValidateJWT("valmorification", "test-secret")
		if err == nil {
			t.Fatal("error == nil, should fail for token is malformed")
		}

		if !errors.Is(err, jwt.ErrTokenMalformed) {
			t.Errorf("Expected token is malformed error, Got: %v", err)
		}
	})

	t.Run("test expire token fails", func(t *testing.T) {
		userID, err := uuid.Parse("357fa79d-5346-4c2e-b7d2-23fe0a240528")
		if err != nil {
			t.Fatalf("%v", err.Error())
		}

		tokenString, err := MakeJWT(userID, "test-secret", -15*time.Second)
		if err != nil {
			t.Fatalf("%v", err.Error())
		}

		_, err = ValidateJWT(tokenString, "test-secret")
		if err == nil {
			t.Fatal("error == nil, should fail for expired token")
		}

		if !errors.Is(err, jwt.ErrTokenExpired) {
			t.Errorf("Expected token token expired error, Got: %v", err)
		}
	})
}
