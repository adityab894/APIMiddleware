package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	key := os.Getenv("DEMO_API_KEY")
	if key == "" {
		log.Fatal("Set DEMO_API_KEY before starting the server")
	}
	server := &http.Server{
		Addr:              "127.0.0.1:8080",
		Handler:           newAPI(key),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Println("Orders API listening at http://" + server.Addr)
	log.Fatal(server.ListenAndServe())
}

func newAPI(key string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", health)
	mux.Handle("GET /orders", requireAPIKey(key, http.HandlerFunc(orders)))

	return requestID(logging(mux))
}

func health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func orders(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, []map[string]string{
		{"id": "ORD-101", "status": "shipped"},
		{"id": "ORD-102", "status": "processing"},
	})
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("writing response: %v", err)
	}
}
