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

type chirp struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Body      string    `json:"body"`
	UserID    uuid.UUID `json:"user_id"`
}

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

func (a *apiConfig) handlerChirpsGet(w http.ResponseWriter, r *http.Request) {
	// get chirps from db
	dbChirps, err := a.dbPtr.GetChirps(r.Context())
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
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

	respondWithJSON(w, http.StatusOK, chirpSlice)
}

func (a *apiConfig) handlerChirpByIDGet(w http.ResponseWriter, r *http.Request) {
	// get {chirpID} from path value and parse the string into UUID
	chirpID, err := uuid.Parse(r.PathValue("chirpID"))
	if err != nil {
		respondWithError(w, http.StatusNotFound, fmt.Sprintf("error parsing chirp id: %v", err))
		return
	}
	// get chirp from database based on chirpID
	dbChirp, err := a.dbPtr.GetChirp(r.Context(), chirpID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, err.Error())
		return
	}
	// load up user struct for response.
	respondWithJSON(w, http.StatusOK, chirp{
		ID:        dbChirp.ID,
		CreatedAt: dbChirp.CreatedAt,
		UpdatedAt: dbChirp.UpdatedAt,
		Body:      dbChirp.Body,
		UserID:    dbChirp.UserID,
	})
}

func (a *apiConfig) handlerChirpsPost(w http.ResponseWriter, r *http.Request) {
	// get bearer token
	tokenString, err := auth.GetBearerToken(r.Header)
	if err != nil {
		log.Printf("%v\n", err)
		respondWithError(w, http.StatusUnauthorized, "Authentication failed")
		return
	}
	// validate jwt
	validUserID, err := auth.ValidateJWT(tokenString, a.secret)
	if err != nil {
		log.Printf("%v\n", err)
		respondWithError(w, http.StatusUnauthorized, "Authentication failed")
		return
	}
	// decode http request into json
	decoder := json.NewDecoder(r.Body)
	decodedChirp := chirp{}
	if err := decoder.Decode(&decodedChirp); err != nil {
		respondWithError(w, http.StatusInternalServerError, fmt.Sprintf("error decoding http request: %v", err))
		return
	}
	// chirp body length check
	if len(decodedChirp.Body) > 140 {
		respondWithError(w, http.StatusBadRequest, "Chirp is too long")
		return
	}
	// check for bad words
	if err := chirpFilter(decodedChirp.Body); err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error())
		return
	}
	// load up db params
	timeNow := time.Now()
	dbInsertChirpParams := database.InsertChirpParams{
		ID:        uuid.New(),
		CreatedAt: timeNow,
		UpdatedAt: timeNow,
		Body:      decodedChirp.Body,
		UserID:    validUserID,
	}
	// insert chirp into database
	dbChirp, err := a.dbPtr.InsertChirp(r.Context(), dbInsertChirpParams)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}
	// load up user struct for response.
	respondWithJSON(w, http.StatusCreated, chirp{
		ID:        dbChirp.ID,
		CreatedAt: dbChirp.CreatedAt,
		UpdatedAt: dbChirp.UpdatedAt,
		Body:      dbChirp.Body,
		UserID:    dbChirp.UserID,
	})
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
		log.Printf("get user by email from db: %v\n", err)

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
