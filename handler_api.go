package main

import (
	"encoding/json"
	"fmt"
	"github.com/PotatoesInHD/chirpy/internal/database"
	"github.com/google/uuid"
	"io"
	"net/http"
	"time"
)

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	io.WriteString(w, "OK")
}

func chirpHandler(w http.ResponseWriter, r *http.Request) {
	type chirp struct {
		Body         string `json:"body"`
		Cleaned_body string `json:"cleaned_body"`
	}
	decoder := json.NewDecoder(r.Body)
	decodedChirp := chirp{}
	err := decoder.Decode(&decodedChirp)
	if err != nil {
		respondWithError(w, 500, fmt.Sprintf("error decoding parameters: %s", err))
		return
	}

	if len(decodedChirp.Body) > 140 {
		respondWithError(w, 400, "Chirp is too long")
		return
	}

	decodedChirp.Cleaned_body = chirpFilter(decodedChirp.Body)
	respondWithJSON(w, 200, decodedChirp)
}

func (a *apiConfig) createUserHandler(w http.ResponseWriter, r *http.Request) {
	type user struct {
		ID        uuid.UUID `json:"id"`
		CreatedAt time.Time `json:"created_at"`
		UpdatedAt time.Time `json:"updated_at"`
		Email     string    `json:"email"`
	}
	// decode http request into json
	decoder := json.NewDecoder(r.Body)
	decodedUser := user{}
	if err := decoder.Decode(&decodedUser); err != nil {
		respondWithError(w, 500, fmt.Sprintf("error decoding parameters: %s", err))
		return
	}
	// load up db params
	timeNow := time.Now()
	dbCreateUserParams := database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: timeNow,
		UpdatedAt: timeNow,
		Email:     decodedUser.Email,
	}
	// create user in db
	dbUser, err := a.dbPtr.CreateUser(r.Context(), dbCreateUserParams)
	if err != nil {
		respondWithError(w, 500, fmt.Sprintf("error creating user in db: %s", err))
		return
	}
	// load up user struct for response. HTTP 201 Created successful response status code
	respondWithJSON(w, 201, user{
		ID:        dbUser.ID,
		CreatedAt: dbUser.CreatedAt,
		UpdatedAt: dbUser.UpdatedAt,
		Email:     dbUser.Email,
	})
}
