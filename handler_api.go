package main

import (
	"encoding/json"
	"fmt"
	"github.com/PotatoesInHD/chirpy/internal/auth"
	"github.com/PotatoesInHD/chirpy/internal/database"
	"github.com/google/uuid"
	"io"
	"log"
	"net/http"
	"time"
)

type user struct {
	ID               uuid.UUID `json:"id"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
	Password         string    `json:"password"`
	Email            string    `json:"email"`
	ExpiresInSeconds int       `json:"expires_in_seconds"`
	Token            string    `json:"token"`
}

func handlerHealthGet(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	io.WriteString(w, "OK")
}

func (a *apiConfig) handlerCreateUsersPost(w http.ResponseWriter, r *http.Request) {
	// decode http request into json
	decoder := json.NewDecoder(r.Body)
	decodedUser := user{}
	if err := decoder.Decode(&decodedUser); err != nil {
		respondWithError(w, http.StatusInternalServerError, fmt.Sprintf("error decoding http request: %v", err))
		return
	}
	// get password hash to store in db
	hashPass, err := auth.HashPassword(decodedUser.Password)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}
	// load up db params
	timeNow := time.Now()
	dbCreateUserParams := database.CreateUserParams{
		ID:             uuid.New(),
		CreatedAt:      timeNow,
		UpdatedAt:      timeNow,
		HashedPassword: hashPass,
		Email:          decodedUser.Email,
	}
	// create user in db
	dbUser, err := a.dbPtr.CreateUser(r.Context(), dbCreateUserParams)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, fmt.Sprintf("error creating user in db: %v", err))
		return
	}
	// load up user struct for response.
	respondWithJSON(w, http.StatusCreated, user{
		ID:        dbUser.ID,
		CreatedAt: dbUser.CreatedAt,
		UpdatedAt: dbUser.UpdatedAt,
		// dont respond with password or hash
		Email: dbUser.Email,
	})
}

func (a *apiConfig) handlerLoginPost(w http.ResponseWriter, r *http.Request) {
	// decode http request into json
	decoder := json.NewDecoder(r.Body)
	decodedUser := &user{}
	if err := decoder.Decode(&decodedUser); err != nil {
		respondWithError(w, http.StatusInternalServerError, fmt.Sprintf("error decoding http request: %v", err))
		return
	}
	// get user from db
	dbUser, err := a.dbPtr.GetUserByEmail(r.Context(), decodedUser.Email)
	if err != nil {
		log.Printf("%v\n", err)
		respondWithError(w, http.StatusUnauthorized, "Incorrect email or password")
		return
	}
	// check if password is a match to users hash.
	matchPass, err := auth.CheckPasswordHash(decodedUser.Password, dbUser.HashedPassword)
	if err != nil {
		log.Printf("%v\n", err)
		respondWithError(w, http.StatusUnauthorized, "Incorrect email or password")
		return
	}
	if !matchPass {
		respondWithError(w, http.StatusUnauthorized, "Incorrect email or password")
		return
	}
	// check expiration time, clamp to 1hr maximum
	expiresIn := time.Duration(decodedUser.ExpiresInSeconds) * time.Second
	if expiresIn <= 0 || expiresIn > time.Hour {
		expiresIn = time.Hour
	}
	// create JWT
	tokenString, err := auth.MakeJWT(dbUser.ID, a.secret, expiresIn)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, err.Error())
		return
	}
	// load up user struct for response.
	respondWithJSON(w, http.StatusOK, user{
		ID:        dbUser.ID,
		CreatedAt: dbUser.CreatedAt,
		UpdatedAt: dbUser.UpdatedAt,
		// dont respond with password or hash
		Email: dbUser.Email,
		Token: tokenString,
	})
}
