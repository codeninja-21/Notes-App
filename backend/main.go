package main

import (
	"log"
	"net/http"
	"notes-backend/database"
	"notes-backend/handlers"
	"notes-backend/middleware"
	"os"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
	"github.com/rs/cors"
)

func main() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	// Initialize database
	if err := database.InitDB(); err != nil {
		log.Fatal("Failed to initialize database:", err)
	}
	defer database.CloseDB()

	// Create router
	r := mux.NewRouter()

	// Apply logging middleware to all routes
	r.Use(middleware.LoggingMiddleware)

	// Public routes
	r.HandleFunc("/register", handlers.Register).Methods("POST", "OPTIONS")
	r.HandleFunc("/login", handlers.Login).Methods("POST", "OPTIONS")

	// Protected routes (require JWT) - All notes endpoints are now private
	protected := r.PathPrefix("").Subrouter()
	protected.Use(middleware.AuthMiddleware)
	protected.HandleFunc("/notes", handlers.GetNotes).Methods("GET", "OPTIONS")
	protected.HandleFunc("/notes/{id}", handlers.GetNoteByID).Methods("GET", "OPTIONS")
	protected.HandleFunc("/notes", handlers.CreateNote).Methods("POST", "OPTIONS")
	protected.HandleFunc("/notes/{id}", handlers.DeleteNote).Methods("DELETE", "OPTIONS")

	// CORS configuration
	c := cors.New(cors.Options{
		AllowedOrigins:   []string{"http://localhost:3000", "http://localhost:3001", "http://frontend:3000"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Content-Type", "Authorization"},
		AllowCredentials: true,
	})

	handler := c.Handler(r)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	if err := http.ListenAndServe(":"+port, handler); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
