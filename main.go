package main

import (
	//"fmt"
	"fmt"
	"io"
	"log"
	"net/http"
	"sync/atomic"
	"encoding/json"
)


type apiConfig struct {
	fileServerHits atomic.Int32
}

func (a *apiConfig) hitsHandler(w http.ResponseWriter,req *http.Request) {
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

func (a *apiConfig) resetHitsHandler(w http.ResponseWriter,req *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	a.fileServerHits.Store(0)
	io.WriteString(w, fmt.Sprintf("Hits: %d", a.fileServerHits.Load()))
}

func (a *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a.fileServerHits.Add(1)
		next.ServeHTTP(w, r)
	})
}


type Server struct {
	ServeMux http.Handler
	Addr string
}


func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	io.WriteString(w, "OK")
}


func chirpHandler(w http.ResponseWriter, r *http.Request) {
	type chirp struct {Body string `json:"body"`;Valid bool	`json:"valid"`}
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

    params.Valid = true
    respondWithJSON(w, 200, params)
}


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


func main() {
	apiCfg := apiConfig{fileServerHits: atomic.Int32{},}
	mux := http.NewServeMux()
	s := Server{ServeMux: mux, Addr: ":8080",}
	mux.HandleFunc("GET /api/healthz", healthHandler)
	mux.HandleFunc("GET /admin/metrics", apiCfg.hitsHandler)
	mux.HandleFunc("POST /admin/reset", apiCfg.resetHitsHandler)
	mux.HandleFunc("POST /api/validate_chirp", chirpHandler)

	fileHandler := http.StripPrefix("/app/", http.FileServer(http.Dir(".")))
	mux.Handle("GET /app/", apiCfg.middlewareMetricsInc(fileHandler))
	log.Fatal(http.ListenAndServe(s.Addr, s.ServeMux))
}
