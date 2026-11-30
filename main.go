package main

import (
	"log"
	"net/http"
	"os"

	"house-backend/db"
	"house-backend/handlers"

	"github.com/joho/godotenv"
)

func enableCORS(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}
		next(w, r)
	}
}

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	PORT := os.Getenv("PORT")
	if PORT == "" {
		return
	}
	db.InitDB()
	defer db.DB.Close()

	http.HandleFunc("/api/auth/login", enableCORS(handlers.HandleLogin))

	http.HandleFunc("/api/cinema/flatmates", enableCORS(handlers.HandleListFlatmates))
	http.HandleFunc("/api/cinema/movies/new", enableCORS(handlers.HandleNewMovie))
	http.HandleFunc("/api/cinema/movies/toggle-status", enableCORS(handlers.HandleToggleWatchStatus))
	http.HandleFunc("/api/cinema/movies/watch-list", enableCORS(handlers.HandleGetWatchMovies))
	http.HandleFunc("/api/cinema/movies/spin-pool", enableCORS(handlers.HandleSpinPool))
	http.HandleFunc("/api/cinema/movies/winner", enableCORS(handlers.HandleMovieWinner))
	http.HandleFunc("/api/cinema/movies/length", enableCORS(handlers.HandleUpdateMovieLength))

	log.Println("Server running on http://localhost:" + PORT)
	if err := http.ListenAndServe(":"+PORT, nil); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}