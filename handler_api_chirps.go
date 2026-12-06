package main

import (
	"encoding/json"
	"github.com/PotatoesInHD/chirpy/internal/auth"
	"github.com/PotatoesInHD/chirpy/internal/database"
	"github.com/google/uuid"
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

func (a *apiConfig) handlerChirpsGet(w http.ResponseWriter, r *http.Request) {
	// get chirps from db
	dbChirps, err := a.dbPtr.GetChirps(r.Context())
	if err != nil {
		log.Printf("%v\n", err)
		respondWithError(w, http.StatusInternalServerError, "couldn't retrieve chirps")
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
	// respond with list of chirps
	respondWithJSON(w, http.StatusOK, chirpSlice)
}

func (a *apiConfig) handlerChirpByIDGet(w http.ResponseWriter, r *http.Request) {
	// get {chirpID} from path value and parse the string into UUID
	chirpID, err := uuid.Parse(r.PathValue("chirpID"))
	if err != nil {
		log.Printf("%v", err)
		respondWithError(w, http.StatusNotFound, "error getting chirp id")
		return
	}
	// get chirp from database based on chirpID
	dbChirp, err := a.dbPtr.GetChirp(r.Context(), chirpID)
	if err != nil {
		log.Printf("%v\n", err)
		respondWithError(w, http.StatusNotFound, "chirp doesn't exist")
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
	// decode http request json into struct
	decoder := json.NewDecoder(r.Body)
	decodedChirp := chirp{}
	if err := decoder.Decode(&decodedChirp); err != nil {
		log.Printf("%v", err)
		respondWithError(w, http.StatusInternalServerError, "error decoding http request")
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
		log.Printf("%v\n", err)
		respondWithError(w, http.StatusInternalServerError, "error creating chirp")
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

func (a *apiConfig) handlerChirpByIDDelete(w http.ResponseWriter, r *http.Request) {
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
	// get {chirpID} from path value and parse the string into UUID
	chirpID, err := uuid.Parse(r.PathValue("chirpID"))
	if err != nil {
		log.Printf("%v", err)
		respondWithError(w, http.StatusNotFound, "error getting chirp id")
		return
	}
	// get chirp from database based on chirpID
	dbChirp, err := a.dbPtr.GetChirp(r.Context(), chirpID)
	if err != nil {
		log.Printf("%v\n", err)
		respondWithError(w, http.StatusNotFound, "chirp doesn't exist")
		return
	}
	// confirm user id's match
	if dbChirp.UserID != validUserID {
		respondWithError(w, http.StatusForbidden, "Not authorized to delete this chirp")
		return
	}
	// load up db params
	dbDeleteChirpParams := database.DeleteChirpParams{ID: dbChirp.ID, UserID: validUserID}
	// delete chirp from db
	if err := a.dbPtr.DeleteChirp(r.Context(), dbDeleteChirpParams); err != nil {
		log.Printf("%v\n", err)
		respondWithError(w, http.StatusInternalServerError, "error deleting chirp")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
