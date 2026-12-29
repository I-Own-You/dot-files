package main

import (
	"log"
	"net/http"
	"time"
	"websockets/internal/api"
)

// run from the websockets folder: go run ./cmd/websocket
func main() {
	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	mux.HandleFunc("GET /{$}", api.MainPage)
	mux.HandleFunc("GET /ws", api.HandleWS)

	server := &http.Server{Addr: "localhost:3000", Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(server.ListenAndServe())
}
