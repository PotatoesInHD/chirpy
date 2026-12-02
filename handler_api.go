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

func handlerHealthGet(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	io.WriteString(w, "OK")
}

func (a *apiConfig) handlerChirpsPost(w http.ResponseWriter, r *http.Request) {
	type chirp struct {
		ID        uuid.UUID `json:"id"`
		CreatedAt time.Time `json:"created_at"`
		UpdatedAt time.Time `json:"updated_at"`
		Body      string    `json:"body"`
		UserID    uuid.UUID `json:"user_id"`
	}
	// decode http request into json
	decoder := json.NewDecoder(r.Body)
	decodedChirp := chirp{}
	err := decoder.Decode(&decodedChirp)
	if err != nil {
		respondWithError(w, 500, fmt.Sprintf("error decoding parameters: %s", err))
		return
	}
	// chirp body length check
	if len(decodedChirp.Body) > 140 {
		respondWithError(w, 400, "Chirp is too long")
		return
	}
	// check for bad words
	if err = chirpFilter(decodedChirp.Body); err != nil {
		respondWithError(w, 400, err.Error())
	}
	// load up db params
	timeNow := time.Now()
	dbInsertChirpParams := database.InsertChirpParams{
		ID:        uuid.New(),
		CreatedAt: timeNow,
		UpdatedAt: timeNow,
		Body:      decodedChirp.Body,
		UserID:    decodedChirp.UserID,
	}
	// insert chirp into database
	dbChirp, err := a.dbPtr.InsertChirp(r.Context(), dbInsertChirpParams)
	if err != nil {
		respondWithError(w, 500, err.Error())
	}
	// load up user struct for response. HTTP 201 Created successful response status code
	respondWithJSON(w, 201, chirp{
		ID:        dbChirp.ID,
		CreatedAt: dbChirp.CreatedAt,
		UpdatedAt: dbChirp.UpdatedAt,
		Body:      dbChirp.Body,
		UserID:    dbChirp.UserID,
	})
}

func (a *apiConfig) handlerCreateUsersPost(w http.ResponseWriter, r *http.Request) {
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
