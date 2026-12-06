package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"sync/atomic"

	"github.com/PotatoesInHD/chirpy/internal/database"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

type apiConfig struct {
	fileServerHits atomic.Int32
	dbPtr          *database.Queries
	platform       string
	secret         string
}

type Server struct {
	ServeMux http.Handler
	Addr     string
}

func main() {
	// load env variables
	godotenv.Load()
	dbURL := os.Getenv("DB_URL")
	platform := os.Getenv("PLATFORM")
	secret := os.Getenv("SECRET")
	// open database
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("error opening database: %v", err)
	}
	// config to store and access things
	apiCfg := apiConfig{fileServerHits: atomic.Int32{}, dbPtr: database.New(db), platform: platform, secret: secret}
	// multiplexer that routes http stuff to different handlers
	mux := http.NewServeMux()
	// configure server
	s := Server{ServeMux: mux, Addr: ":8080"}
	// configure api handlers and patterns
	mux.HandleFunc("GET /api/healthz", handlerHealthGet)
	mux.HandleFunc("GET /api/chirps", apiCfg.handlerChirpsGet)
	mux.HandleFunc("GET /api/chirps/{chirpID}", apiCfg.handlerChirpByIDGet)
	mux.HandleFunc("DELETE /api/chirps/{chirpID}", apiCfg.handlerChirpByIDDelete)
	mux.HandleFunc("POST /api/chirps", apiCfg.handlerChirpsPost)
	mux.HandleFunc("POST /api/users", apiCfg.handlerCreateUsersPost)
	mux.HandleFunc("POST /api/login", apiCfg.handlerLoginPost)
	mux.HandleFunc("POST /api/refresh", apiCfg.handlerTokenRefreshPost)
	mux.HandleFunc("POST /api/revoke", apiCfg.handlerTokenRevokePost)
	mux.HandleFunc("POST /api/polka/webhooks", apiCfg.handlerChirpyUpgradePost)
	mux.HandleFunc("PUT /api/users", apiCfg.handlerUpdateUsersPut)
	// configure admin handlers and patterns
	mux.HandleFunc("GET /admin/metrics", apiCfg.handlerHitsGet)
	mux.HandleFunc("POST /admin/reset", apiCfg.handlerResetPost)
	// strip prefix since url path doesnt match servers file path
	handlerFileGet := http.StripPrefix("/app/", http.FileServer(http.Dir(".")))
	// handler is registered using Handle instead of HandleFunc to allow use of middleware
	mux.Handle("GET /app/", apiCfg.middlewareMetricsInc(handlerFileGet))
	// starts server
	log.Fatal(http.ListenAndServe(s.Addr, s.ServeMux))
}
