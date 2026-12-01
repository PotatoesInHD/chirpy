package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"slices"
)


func respondWithError(w http.ResponseWriter, code int, msg string) {
	type errorRespond struct {
		Error string `json:"error"`
	}
	respBody := errorRespond{Error: msg,}
	respondWithJSON(w, code, respBody)
}


func respondWithJSON(w http.ResponseWriter, code int, payload any) {
	respBody := payload
	res, err := json.Marshal(respBody)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error": "Something went wrong"}`))
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(res)
}


func chirpFilter(body string) string {
	badWords := []string{"kerfuffle", "sharbert", "fornax"}
	newBodySlice := strings.Split(body, " ")
	for i, word := range newBodySlice {
		if slices.Contains(badWords, strings.ToLower(word)) {
			newBodySlice[i] = "****"
		}
	}
	newBody := strings.Join(newBodySlice, " ")
	return newBody
}
