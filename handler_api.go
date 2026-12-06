package main

import (
	"database/sql"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/PotatoesInHD/chirpy/internal/auth"
	"github.com/PotatoesInHD/chirpy/internal/database"
	"github.com/google/uuid"
)

// 60days
const refreshTokenTTL = 60 * 24 * time.Hour

type user struct {
	ID           uuid.UUID `json:"id"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	Password     string    `json:"password"`
	Email        string    `json:"email"`
	Token        string    `json:"token"`
	RefreshToken string    `json:"refresh_token"`
	IsChirpyRed  bool      `json:"is_chirpy_red"`
}

func handlerHealthGet(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	io.WriteString(w, "OK")
}

func (a *apiConfig) handlerCreateUsersPost(w http.ResponseWriter, r *http.Request) {
	// decode http request json into struct
	decoder := json.NewDecoder(r.Body)
	decodedUser := user{}
	if err := decoder.Decode(&decodedUser); err != nil {
		log.Printf("%v", err)
		respondWithError(w, http.StatusInternalServerError, "error executing http request")
		return
	}
	// get password hash to store in db
	hashPass, err := auth.HashPassword(decodedUser.Password)
	if err != nil {
		log.Printf("%v", err)
		respondWithError(w, http.StatusInternalServerError, "error creating hash")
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
		log.Printf("%v", err)
		respondWithError(w, http.StatusInternalServerError, "error creating user in db")
		return
	}
	// load up user struct for response.
	respondWithJSON(w, http.StatusCreated, user{
		ID:        dbUser.ID,
		CreatedAt: dbUser.CreatedAt,
		UpdatedAt: dbUser.UpdatedAt,
		// dont respond with password or hash
		Email:       dbUser.Email,
		IsChirpyRed: dbUser.IsChirpyRed,
	})
}

func (a *apiConfig) handlerLoginPost(w http.ResponseWriter, r *http.Request) {
	// decode http request json into struct
	decoder := json.NewDecoder(r.Body)
	decodedUser := &user{}
	if err := decoder.Decode(&decodedUser); err != nil {
		log.Printf("%v", err)
		respondWithError(w, http.StatusInternalServerError, "error decoding http request")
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
	// create JWT
	jwtTokenString, err := auth.MakeJWT(dbUser.ID, a.secret, 1*time.Hour)
	if err != nil {
		log.Printf("%v\n", err)
		respondWithError(w, http.StatusUnauthorized, "error authorizing user")
		return
	}
	// load up db params
	timeNow := time.Now()
	dbTokenRefreshParams := database.InsertRefreshTokenParams{
		Token:     auth.MakeRefreshToken(),
		CreatedAt: timeNow,
		UpdatedAt: timeNow,
		ExpiresAt: sql.NullTime{Time: timeNow.Add(refreshTokenTTL), Valid: true},
		RevokedAt: sql.NullTime{},
		UserID:    dbUser.ID,
	}
	// insert refresh token into db
	dbRefreshToken, err := a.dbPtr.InsertRefreshToken(r.Context(), dbTokenRefreshParams)
	if err != nil {
		log.Printf("%v\n", err)
		respondWithError(w, http.StatusInternalServerError, "database error")
		return
	}
	// load up user struct for response.
	respondWithJSON(w, http.StatusOK, user{
		ID:        dbUser.ID,
		CreatedAt: dbUser.CreatedAt,
		UpdatedAt: dbUser.UpdatedAt,
		// dont respond with password or hash
		Email:        dbUser.Email,
		Token:        jwtTokenString,
		RefreshToken: dbRefreshToken.Token,
		IsChirpyRed:  dbUser.IsChirpyRed,
	})
}

func (a *apiConfig) handlerTokenRefreshPost(w http.ResponseWriter, r *http.Request) {
	// get bearer token
	tokenString, err := auth.GetBearerToken(r.Header)
	if err != nil {
		log.Printf("%v\n", err)
		respondWithError(w, http.StatusUnauthorized, "Authentication failed")
		return
	}
	// get user and token data from db
	dbUserToken, err := a.dbPtr.GetUserByRefreshToken(r.Context(), tokenString)
	if err != nil {
		log.Printf("%v\n", err)
		respondWithError(w, http.StatusUnauthorized, "Authentication failed")
		return
	}
	// check if time now is after token expiration time. Also if revoke true that means revoke time was set.
	if time.Now().After(dbUserToken.ExpiresAt.Time) || dbUserToken.RevokedAt.Valid {
		respondWithError(w, http.StatusUnauthorized, "Authentication failed")
		return
	}
	// create JWT
	jwtTokenString, err := auth.MakeJWT(dbUserToken.ID, a.secret, 1*time.Hour)
	if err != nil {
		log.Printf("%v\n", err)
		respondWithError(w, http.StatusUnauthorized, "error authorizing user")
		return
	}
	// load up access token into anonymous struct for response
	refreshToken := struct {
		Token string `json:"token"`
	}{Token: jwtTokenString}
	respondWithJSON(w, http.StatusOK, refreshToken)
}

func (a *apiConfig) handlerTokenRevokePost(w http.ResponseWriter, r *http.Request) {
	// get bearer token
	tokenString, err := auth.GetBearerToken(r.Header)
	if err != nil {
		log.Printf("%v\n", err)
		respondWithError(w, http.StatusUnauthorized, "Authentication failed")
		return
	}
	// update db, revoke token
	if err = a.dbPtr.RevokeToken(r.Context(), tokenString); err != nil {
		log.Printf("%v\n", err)
		respondWithError(w, http.StatusUnauthorized, "Authentication failed")
		return
	}
	// respond with code only.
	w.WriteHeader(http.StatusNoContent)
}

func (a *apiConfig) handlerUpdateUsersPut(w http.ResponseWriter, r *http.Request) {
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
	decodedUser := user{}
	if err := decoder.Decode(&decodedUser); err != nil {
		log.Printf("%v", err)
		respondWithError(w, http.StatusInternalServerError, "error executing http request")
		return
	}
	// create new hashed pass
	hashedPass, err := auth.HashPassword(decodedUser.Password)
	if err != nil {
		log.Printf("%v", err)
		respondWithError(w, http.StatusInternalServerError, "could not update password")
		return
	}
	// load up db params struct
	dbUpdateUserPassEmailParams := database.UpdateUserPassEmailParams{
		Email:          decodedUser.Email,
		ID:             validUserID,
		HashedPassword: hashedPass,
	}
	// update pass and email in db
	dbUser, err := a.dbPtr.UpdateUserPassEmail(r.Context(), dbUpdateUserPassEmailParams)
	if err != nil {
		log.Printf("%v", err)
		respondWithError(w, http.StatusInternalServerError, "could not update email and password")
		return
	}
	// load up user struct for response.
	respondWithJSON(w, http.StatusOK, user{
		ID:        dbUser.ID,
		CreatedAt: dbUser.CreatedAt,
		UpdatedAt: dbUser.UpdatedAt,
		// dont respond with password or hash
		Email:       dbUser.Email,
		IsChirpyRed: dbUser.IsChirpyRed,
	})
}

func (a *apiConfig) handlerChirpyUpgradePost(w http.ResponseWriter, r *http.Request) {
	type reqData struct {
		UserId string `json:"user_id"`
	}
	type rootReq struct {
		Event string  `json:"event"`
		Data  reqData `json:"data"`
	}
	// validate api key
	apiKey, err := auth.GetApiKey(r.Header)
	if err != nil {
		log.Printf("%v\n", err)
		respondWithError(w, http.StatusUnauthorized, "Authentication failed")
		return
	} else if a.polkaApiKey != apiKey {
		respondWithError(w, http.StatusUnauthorized, "Authentication failed")
		return
	}
	// decode http request json into struct
	decoder := json.NewDecoder(r.Body)
	decodedReq := rootReq{}
	if err := decoder.Decode(&decodedReq); err != nil {
		log.Printf("%v", err)
		respondWithError(w, http.StatusInternalServerError, "error executing http request")
		return
	}
	// if not upgrade event then return no content
	if decodedReq.Event != "user.upgraded" {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	// parse id into uuid to lookup in db
	parsedUUID, err := uuid.Parse(decodedReq.Data.UserId)
	if err != nil {
		log.Printf("%v", err)
		respondWithError(w, http.StatusBadRequest, "error invalid id")
		return
	}
	// updgrade user to chirpy red
	if decodedReq.Event == "user.upgraded" {
		_, err = a.dbPtr.UpdateUserChirpyRed(r.Context(), parsedUUID)
		if err != nil {
			log.Printf("%v", err)
			respondWithError(w, http.StatusNotFound, "error upgrading user")
			return
		}
	}
	// respond with code only.
	w.WriteHeader(http.StatusNoContent)
}
