package main

import (
	"fmt"
	"io"
	"net/http"
)

func (a *apiConfig) handlerHitsGet(w http.ResponseWriter, req *http.Request) {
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
	if a.platform != "dev" {
		// HTTP 403 Forbidden
		respondWithError(w, 403, "access denied")
		return
	}

	if err := a.dbPtr.DeleteUsers(r.Context()); err != nil {
		// HTTP 500 Internal Server Error
		respondWithError(w, 500, fmt.Sprintf("error deleting users: %v", err))
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	a.fileServerHits.Store(0)
	io.WriteString(w, fmt.Sprintf("Hits: %d", a.fileServerHits.Load()))
}

func (a *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
	// closure - http.HandlerFunc is an interface of http.Handler so its a valid return.
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a.fileServerHits.Add(1)
		next.ServeHTTP(w, r)
	})
}
