package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
	"github.com/PotatoesInHD/chirpy/internal/database"
	"github.com/google/uuid"
)

type chirp struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Body      string    `json:"body"`
	UserID    uuid.UUID `json:"user_id"`
}

func handlerHealthGet(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	io.WriteString(w, "OK")
}

func (a *apiConfig) handlerChirpsGet(w http.ResponseWriter, r *http.Request) {
	// get chirps from db
	dbChirps, err := a.dbPtr.GetChirps(r.Context())
	if err != nil {
		// HTTP 500 Internal Server Error
		respondWithError(w, 500, err.Error())
	}
	// fill list of chirps
	chirpSlice := make([]chirp, len(dbChirps))
	for i, dbChirp := range dbChirps {
		chirpSlice[i].ID = dbChirp.ID
		chirpSlice[i].CreatedAt = dbChirp.CreatedAt
		chirpSlice[i].UpdatedAt = dbChirp.UpdatedAt
		chirpSlice[i].Body = dbChirp.Body
		chirpSlice[i].UserID = dbChirp.UserID
	}
	// HTTP 200 OK, successful response status code
	respondWithJSON(w, 200, chirpSlice)
	return
}

func (a *apiConfig) handlerChirpByIDGet(w http.ResponseWriter, r *http.Request) {
	// get {chirpID} from path value and parse the string into UUID
	chirpID, err := uuid.Parse(r.PathValue("chirpID"))
	if err != nil {
		// HTTP 400 Bad Request
		respondWithError(w, 400, fmt.Sprintf("error parsing chirp id: %s", err))
		return
	}
	// get chirp from database based on chirpID
	dbChirp, err := a.dbPtr.GetChirp(r.Context(), chirpID)
	if err != nil {
		// HTTP 404 Not Found
		respondWithError(w, 404, err.Error())
		return
	}
	// load up user struct for response. HTTP 200 OK, successful response status code
	respondWithJSON(w, 200, chirp{
		ID:        dbChirp.ID,
		CreatedAt: dbChirp.CreatedAt,
		UpdatedAt: dbChirp.UpdatedAt,
		Body:      dbChirp.Body,
		UserID:    dbChirp.UserID,
	})
}

func (a *apiConfig) handlerChirpsPost(w http.ResponseWriter, r *http.Request) {
	// decode http request into json
	decoder := json.NewDecoder(r.Body)
	decodedChirp := chirp{}
	if err := decoder.Decode(&decodedChirp); err != nil {
		// HTTP 500 Internal Server Error
		respondWithError(w, 500, fmt.Sprintf("error decoding http request: %s", err))
		return
	}
	// chirp body length check
	if len(decodedChirp.Body) > 140 {
		// HTTP 400 Bad Request
		respondWithError(w, 400, "Chirp is too long")
		return
	}
	// check for bad words
	if err := chirpFilter(decodedChirp.Body); err != nil {
		// HTTP 400 Bad Request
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
		// HTTP 500 Internal Server Error
		respondWithError(w, 500, err.Error())
	}
	// load up user struct for response. HTTP 201 Created successfully response status code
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
		// HTTP 500 Internal Server Error
		respondWithError(w, 500, fmt.Sprintf("error decoding http request: %s", err))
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
		// HTTP 500 Internal Server Error
		respondWithError(w, 500, fmt.Sprintf("error creating user in db: %s", err))
		return
	}
	// load up user struct for response. HTTP 201 Created successfully response status code
	respondWithJSON(w, 201, user{
		ID:        dbUser.ID,
		CreatedAt: dbUser.CreatedAt,
		UpdatedAt: dbUser.UpdatedAt,
		Email:     dbUser.Email,
	})
}
