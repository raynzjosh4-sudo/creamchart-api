package main

import (
	"creamchart-api/internal/auth/api"
	"creamchart-api/internal/auth/functions"
	configfunctions "creamchart-api/internal/config/functions"
	emailapi "creamchart-api/internal/email/api"
	emailfunctions "creamchart-api/internal/email/functions"
	musicapi "creamchart-api/internal/music/api"
	musicfunctions "creamchart-api/internal/music/functions"
	"encoding/json"
	"log"
	"net/http"
	"os"
)

func main() {
	configfunctions.LoadEnv(".env")

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	secret := os.Getenv("AUTH_SECRET")
	authStore := functions.NewStore(secret, "data/users.json")
	otpStore := emailfunctions.NewOTPStore()
	musicEventStore := musicfunctions.NewMusicEventStore()

	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})
	api.RegisterRoutes(mux, authStore, otpStore)
	emailapi.RegisterRoutes(mux, otpStore)
	musicapi.RegisterRoutes(mux, authStore, musicEventStore)

	handler := withCORS(mux)
	log.Printf("CreamChart Go API listening on :%s", port)
	if err := http.ListenAndServe(":"+port, handler); err != nil {
		log.Fatal(err)
	}
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
