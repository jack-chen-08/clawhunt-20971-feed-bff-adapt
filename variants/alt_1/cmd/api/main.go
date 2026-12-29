package main

import (
	"log"
	"net/http"
	"os"

	"example.com/feedbff/internal/feed"
)

func main() {
	addr := ":" + envOr("PORT", "8088")
	handler := feed.NewHandler(feed.Config{})
	log.Printf("feedbff listening on %s", addr)
	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Fatalf("listen: %v", err)
	}
}

func envOr(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
