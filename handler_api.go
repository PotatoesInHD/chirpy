package main

import (
	"net/http"
	"io"
	"encoding/json"
	"fmt"
)


func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	io.WriteString(w, "OK")
}


func chirpHandler(w http.ResponseWriter, r *http.Request) {
	type chirp struct {Body string `json:"body"`;Cleaned_body string `json:"cleaned_body"`}
	decoder := json.NewDecoder(r.Body)
    params := chirp{}
    err := decoder.Decode(&params)
    if err != nil {
    	respondWithError(w, 500, fmt.Sprintf("error decoding parameters: %s", err))
      	return
    }

    if len(params.Body) > 140 {
	   	respondWithError(w, 400, "Chirp is too long")
     	return
    }

    params.Cleaned_body = chirpFilter(params.Body)
    respondWithJSON(w, 200, params)
}
