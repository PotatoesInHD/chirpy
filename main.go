package main

import (
	"log"
	"net/http"
	"sync/atomic"
)


type apiConfig struct {
	fileServerHits atomic.Int32
}


type Server struct {
		ServeMux http.Handler
		Addr string
	}


func main() {
	apiCfg := apiConfig{fileServerHits: atomic.Int32{},}
	//multiplexer that routes http stuff to different handlers
	mux := http.NewServeMux()
	//configure server
	s := Server{ServeMux: mux, Addr: ":8080",}
	//configure handlers and patterns
	mux.HandleFunc("GET /api/healthz", healthHandler)
	mux.HandleFunc("GET /admin/metrics", apiCfg.hitsHandler)
	mux.HandleFunc("POST /admin/reset", apiCfg.resetHitsHandler)
	mux.HandleFunc("POST /api/validate_chirp", chirpHandler)
	//strip prefix since url path doesnt match servers file path
	fileHandler := http.StripPrefix("/app/", http.FileServer(http.Dir(".")))
	//handler is registered using Handle instead of HandleFunc to allow use of middleware
	mux.Handle("GET /app/", apiCfg.middlewareMetricsInc(fileHandler))
	//starts server
	log.Fatal(http.ListenAndServe(s.Addr, s.ServeMux))
}
