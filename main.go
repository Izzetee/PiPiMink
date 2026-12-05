// Package main provides the entry point for the PiPiMink application.
// PiPiMink is a service that intelligently routes user requests to the most
// appropriate AI language model based on the request's requirements.
package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/Izzetee/pipimink/cmd/server"
	_ "github.com/Izzetee/pipimink/docs" // Import generated Swagger docs
	"github.com/Izzetee/pipimink/internal/config"
)

// @title PiPiMink API
// @version 1.0
// @description An intelligent router for AI language model requests
// @contact.name API Support
// @contact.url https://github.com/Izzetee/PiPiMink
// @license.name Apache-2.0
// @license.url https://www.apache.org/licenses/LICENSE-2.0
// @host localhost:8080
// @BasePath /

func main() {
	// Initialize logging with timestamp and file information
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	log.SetOutput(os.Stdout)
	log.Println("Starting PiPiMink...")

	// Load configuration from environment variables or .env file
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}
	log.Printf("Configuration loaded successfully. Using port: %s", cfg.Port)

	if len(os.Args) > 1 && os.Args[1] == "migrate" {
		if err := server.Migrate(cfg); err != nil {
			log.Fatalf("Migration error: %v", err)
		}
		return
	}

	// Start the HTTP server with the loaded configuration
	// SIGTERM/SIGINT cancel ctx; Start then drains in-flight requests and returns nil (exit 0).
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()
	if err := server.Start(ctx, cfg); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
