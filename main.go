package main

import (
//	"fmt"
	"net/http"
	"log"
)


type Server struct{
	ServeMux http.Handler
	Addr string
}

func main() {
	mux := http.NewServeMux()
	s := Server{
		ServeMux: mux,
		Addr: ":8080",
	}

	mux.Handle("/", http.FileServer(http.Dir(".")))
	log.Fatal(http.ListenAndServe(s.Addr, s.ServeMux))
}
