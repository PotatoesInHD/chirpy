package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
)

func (a *apiConfig) handlerHitsGet(w http.ResponseWriter, req *http.Request) {
	// displays how many times file server was hit
	w.WriteHeader(http.StatusOK)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	io.WriteString(w, fmt.Sprintf(
		`<html>
  <body>
    <h1>Welcome, Chirpy Admin</h1>
    <p>Chirpy has been visited %d times!</p>
  </body>
		</html>`, a.fileServerHits.Load()))
}

func (a *apiConfig) handlerResetPost(w http.ResponseWriter, r *http.Request) {
	// for local testing only
	if a.platform != "dev" {
		respondWithError(w, http.StatusForbidden, "access denied")
		return
	}
	// resets database
	if err := a.dbPtr.DeleteUsers(r.Context()); err != nil {
		log.Printf("%v", err)
		respondWithError(w, http.StatusInternalServerError, "error deleting users")
		return
	}
	// clears file server hit count
	a.fileServerHits.Store(0)
	// http response
	w.WriteHeader(http.StatusOK)
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	io.WriteString(w, fmt.Sprintf("Hits: %d", a.fileServerHits.Load()))
}

func (a *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
	// closure - http.HandlerFunc is an interface of http.Handler so its a valid return.
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a.fileServerHits.Add(1)
		next.ServeHTTP(w, r)
	})
}
