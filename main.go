package main

import (
	"log"
	"net/http"

	"rate-limited-api/config"
	"rate-limited-api/handler"
	"rate-limited-api/ratelimiter"
	"rate-limited-api/store"
)

func main() {
	cfg := config.Load()

	statsStore := store.New()
	limiter := ratelimiter.New(cfg.RateLimit, cfg.WindowSeconds)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /request", handler.Request(statsStore, limiter))
	mux.HandleFunc("GET /stats", handler.Stats(statsStore))

	log.Printf("server starting on :%s (rate limit: %d req/%ds)", cfg.Port, cfg.RateLimit, cfg.WindowSeconds)
	if err := http.ListenAndServe(":"+cfg.Port, mux); err != nil {
		log.Fatal(err)
	}
}
