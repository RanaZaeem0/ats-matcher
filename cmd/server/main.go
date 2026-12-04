package main

import (
	"log"
	"net/http"
	"os"

	handler "ats-matcher/api"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/analyze", handler.Handler)

	addr := ":" + port
	log.Printf("ATS Matcher local Go API listening on http://localhost%s/api/analyze", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
