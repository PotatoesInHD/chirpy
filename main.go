package main

import (
	//"fmt"
	"net/http"
	"log"
	"io"
	"sync/atomic"
)


type apiConfig struct {
	fileserverHits atomic.Int32
}

type Server struct {
	ServeMux http.Handler
	Addr string
}


func main() {
	mux := http.NewServeMux()
	s := Server{ServeMux: mux, Addr: ":8080",}
	mux.HandleFunc("/healthz", healthHandler)
	fileHandler := http.StripPrefix("/app/", http.FileServer(http.Dir(".")))
	mux.Handle("GET /app/", fileHandler)
	log.Fatal(http.ListenAndServe(s.Addr, s.ServeMux))
}


func healthHandler (w http.ResponseWriter,req *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	io.WriteString(w, "OK")
}
