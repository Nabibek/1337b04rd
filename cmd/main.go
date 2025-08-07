package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"1337b04rd/internal/adapters/db"
	"1337b04rd/internal/adapters/handler"
	"1337b04rd/internal/adapters/rickmorty"
	"1337b04rd/internal/adapters/s3"
	"1337b04rd/internal/config"
	"1337b04rd/internal/core/service"
	"1337b04rd/pkg/logger"
	"1337b04rd/pkg/session"
)

func main() {
	err := config.LoadEnvFile(".env")
	if err != nil {
		log.Fatal(err)
	}

	port := flag.String("port", "3000", "Port number.")
	// Define the help flag.
	help := flag.Bool("help", false, "Show this screen.")

	// Parse the flags.
	flag.Parse()

	// If the help flag is passed, print usage information.
	if *help {
		printUsage()
		return
	}
	portInt, err := strconv.Atoi(*port)
	if err != nil {
		log.Fatalf("Invalid port number: %s. Port must be a number.", *port)
	}

	// Check if the port is within the allowed range (1-65535).
	if portInt < 1 || portInt > 65535 {
		log.Fatalf("Invalid port number: %d. Port must be between 1 and 65535.", portInt)
	}

	// Check if port is in the restricted list.
	if *port == "9000" || *port == "9001" || *port == "5432" {
		fmt.Println("Error: Port cannot be 9000, 9001, or 5432")
		return
	}
	// Print a message that the program is running on the specified port.
	fmt.Printf("Starting hacker board on port %s...\n", *port)

	// Initialize database and other components
	database := db.InitDB()
	defer db.Close(database)
	logger := logger.NewStdLogger()

	postRepo := db.NewPostgresRepo(database, logger)
	commentRepo := db.NewPostgresRepo(database, logger)
	characterrepo := db.NewPostgresRepo(database, logger)

	s3.InitMinio()
	uploader := s3.NewMinioStorage()
	sessionManager := session.NewSessionManager(*postRepo)
	characterProvider := rickmorty.NewCharacterAdapter()

	postService := service.NewPostService(
		postRepo,
		characterProvider,
		sessionManager,
		uploader,
		commentRepo,
		characterrepo,
		logger,
	)

	postHandler := handler.NewPostHandler(postService, logger)
	router := handler.NewRouter(postHandler)

	if database == nil {
		log.Fatal("Database connection returned nil")
	}

	// Start the server
	fmt.Println("Server starting on http://localhost:" + *port)
	http.ListenAndServe(":"+*port, router)
}

func printUsage() {
	fmt.Println("hacker board\n")
	fmt.Println("Usage:")
	fmt.Println("  1337b04rd [--port <N>]")
	fmt.Println("  1337b04rd --help\n")
	fmt.Println("Options:")
	fmt.Println("  --help       Show this screen.")
	fmt.Println("  --port N     Port number.")
}
