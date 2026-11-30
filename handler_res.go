package main

import (
	"net/http"
	"encoding/json"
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
