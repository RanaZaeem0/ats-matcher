package main

import (
	"bufio"
	"log"
	"net/http"
	"os"
	"strings"

	handler "ats-matcher/api"
)

// loadDotEnv loads KEY=VALUE pairs from a .env file into the process environment
// for local development. Values from the file take precedence over inherited
// placeholders (a stale exported key is a common footgun), and Vercel injects
// real env vars so the file is simply absent there.
func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(strings.TrimPrefix(key, "export "))
		value = strings.Trim(strings.TrimSpace(value), `"'`)
		if key == "" || value == "" {
			continue
		}
		_ = os.Setenv(key, value)
	}
}

func main() {
	loadDotEnv(".env")

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/analyze", handler.Handler)
	mux.HandleFunc("/api/enhance", handler.EnhanceHandler)

	addr := ":" + port
	log.Printf("ATS Matcher local Go API listening on http://localhost%s/api/analyze and /api/enhance", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
