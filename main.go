package main

import (
	//"fmt"
	"fmt"
	"io"
	"log"
	"net/http"
	"sync/atomic"
)


type apiConfig struct {
	fileserverHits atomic.Int32
}

func (a *apiConfig) hitsHandler(w http.ResponseWriter,req *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	io.WriteString(w, fmt.Sprintf("Hits: %d", a.fileserverHits.Load()))
}

func (a *apiConfig) resetHitsHandler(w http.ResponseWriter,req *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	a.fileserverHits.Store(0)
	io.WriteString(w, fmt.Sprintf("Hits: %d", a.fileserverHits.Load()))
}

func (a *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a.fileserverHits.Add(1)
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


func main() {
	apiCfg := apiConfig{}
	mux := http.NewServeMux()
	s := Server{ServeMux: mux, Addr: ":8080",}
	mux.HandleFunc("/healthz", healthHandler)
	mux.HandleFunc("/metrics", apiCfg.hitsHandler)
	mux.HandleFunc("/reset", apiCfg.resetHitsHandler)

	fileHandler := http.StripPrefix("/app/", http.FileServer(http.Dir(".")))
	mux.Handle("GET /app/", apiCfg.middlewareMetricsInc(fileHandler))
	log.Fatal(http.ListenAndServe(s.Addr, s.ServeMux))
}
