package main

import (
	"log"

	"github.com/osto-assignment/internal/cli"
	"github.com/osto-assignment/internal/config"
	"github.com/osto-assignment/internal/database"
	"github.com/osto-assignment/internal/logger"
	"github.com/osto-assignment/internal/repository"
	"github.com/osto-assignment/internal/service"
)

func main() {
	// Initialize logger
	logger.Init()

	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Connect to database
	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Ensure we rely strictly on golang-migrate, as per assignment instructions.
	// AutoMigrate is disabled.

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)
	sessionRepo := repository.NewSessionRepository(db)

	// Initialize services
	mfaService := service.NewMFAService(userRepo)
	authService := service.NewAuthService(userRepo, sessionRepo, mfaService, cfg)
	userService := service.NewUserService(userRepo)

	// Initialize CLI and run
	appCLI := cli.NewAppCLI(authService, mfaService, userService)
	appCLI.Run()
}
