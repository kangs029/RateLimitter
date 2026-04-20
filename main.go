package main

import (
	"log"
	"net/http"

	"rate-limited-api/handler"
	"rate-limited-api/ratelimiter"
	"rate-limited-api/store"
)

func main() {
	statsStore := store.New()
	limiter := ratelimiter.New(5, 60) // 5 requests per 60 seconds

	mux := http.NewServeMux()
	mux.HandleFunc("POST /request", handler.Request(statsStore, limiter))
	mux.HandleFunc("GET /stats", handler.Stats(statsStore))

	log.Println("server starting on :8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
