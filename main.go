package main

import (
	"os"
	"log"
	"net/http"
	"sync/atomic"
	"database/sql"
	_ "github.com/lib/pq"
	"github.com/joho/godotenv"
	"github.com/PotatoesInHD/chirpy/internal/database"
)


type apiConfig struct {
	fileServerHits atomic.Int32
	dbPtr  *database.Queries

}

type Server struct {
		ServeMux http.Handler
		Addr string
	}


func main() {
	//load env variables
	godotenv.Load()
	dbURL := os.Getenv("DB_URL")
	//open database
	db, err := sql.Open("postgres", dbURL)
		if err != nil {
			log.Fatalf("error opening database: %v", err)
		}
	//config to store and access things
	apiCfg := apiConfig{fileServerHits: atomic.Int32{}, dbPtr: database.New(db)}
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
