package main

import (
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	"thugcorp.io/bria_hackathon/handler"
	"thugcorp.io/bria_hackathon/logger"
	"thugcorp.io/bria_hackathon/service"
)

func initialiseLogger() *logger.Logger {
	logInstance, err := logger.NewLogger("app.log")
	if err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}
	return logInstance
}

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file. Using defaults")
	}

	// Initialize logger
	logInstance := initialiseLogger()
	defer logInstance.Close()

	// Initialise serices and handlers
	apiKey := os.Getenv("BRIA_API_KEY")
	if apiKey == "" {
		logInstance.Error("BRIA_API_KEY is not set in environment variables", nil)
		return
	}
	baseURL := os.Getenv("BASEURL")
	if baseURL == "" {
		logInstance.Error("BASEURL is not set in environment variables", nil)
		return
	}
	briaService := service.NewBriaService(&apiKey, &baseURL, logInstance)

	imageHandler := handler.NewImageHandler(briaService, logInstance)
	dashboardHandler := handler.NewDashboardHandler(logInstance)

	// Create router and register routes
	mux := http.NewServeMux()
	imageHandler.RegisterRoutes(mux)
	dashboardHandler.RegisterRoutes(mux)

	// Serve static files
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./templates/static"))))

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("Server starting on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
	log.Println("Server stopped")
}
