package main

import (
	"log"
	"net/http"

	"rate-limited-api/handler"
	"rate-limited-api/store"
)

func main() {
	statsStore := store.New()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /request", handler.Request(statsStore))
	mux.HandleFunc("GET /stats", handler.Stats(statsStore))

	log.Println("server starting on :8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
