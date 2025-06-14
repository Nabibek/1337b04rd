package main

import (
	"bufio"
	"fmt"
	"net/http"
	"os"
	"strings"
	// "context"
	// "database/sql"
	// "flag"
	// "fmt"
	// "log/slog"
	// "net/http"
	// "os"
	// "os/signal"
	// "syscall"
	// "time"
	// "github.com/joho/godotenv"
	// _ "github.com/lib/pq"
	// "internal/adapters/http"
	// "internal/adapters/postgres"
	// "internal/adapters/s3"
	// "internal/domain"
	// "internal/pkg/rickmorty"
)

func main() {
	err := loadEnvFile(".env")
	if err != nil {
		fmt.Println(err)
	}

	port := os.Getenv("PORT")
	if port == "" {
		fmt.Println("PORT value is not assigned")
	}

	http.HandleFunc("/", handler)
	http.HandleFunc("/a", handler)

	fmt.Println("Server starting on port", port)
	http.ListenAndServe(":"+port, nil)
}

func handler(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "static/templates/create-post.html") 
}

func loadEnvFile(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()

		if strings.HasPrefix(line, "#") || strings.TrimSpace(line) == "" {
			continue
		}

		parts := strings.SplitN(line, "=", 2)

		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		os.Setenv(key, value)
	}
	return scanner.Err()
}

// func main() {
// 	// Load environment variables
// 	err := godotenv.Load()
// 	if err != nil {
// 		slog.Warn("No .env file found")
// 	}

// 	// Parse command line flags
// 	port := flag.Int("port", 8080, "port to listen on")
// 	flag.Parse()

// 	// Set up database connection
// 	db, err := sql.Open("postgres", os.Getenv("DATABASE_URL"))
// 	if err != nil {
// 		slog.Error("failed to connect to database", "error", err)
// 		os.Exit(1)
// 	}
// 	defer db.Close()

// 	// Verify database connection
// 	if err := db.Ping(); err != nil {
// 		slog.Error("failed to ping database", "error", err)
// 		os.Exit(1)
// 	}

// 	// Set up S3 storage
// 	s3Storage, err := s3.NewS3Storage(
// 		os.Getenv("S3_ENDPOINT"),
// 		os.Getenv("S3_ACCESS_KEY"),
// 		os.Getenv("S3_SECRET_KEY"),
// 		os.Getenv("S3_BUCKET"),
// 		os.Getenv("S3_REGION") == "true",
// 	)
// 	if err != nil {
// 		slog.Error("failed to create S3 storage", "error", err)
// 		os.Exit(1)
// 	}

// 	// Set up Rick and Morty client
// 	rmClient, err := rickmorty.NewClient()
// 	if err != nil {
// 		slog.Error("failed to create Rick and Morty client", "error", err)
// 		os.Exit(1)
// 	}

// 	// Initialize repositories
// 	postRepo := postgres.NewPostgresPostRepository(db)
// 	userRepo := postgres.NewPostgresUserRepository(db)

// 	// Initialize services
// 	boardService := domain.NewBoardService(postRepo, userRepo, rmClient, s3Storage)

// 	// Initialize archiver
// 	archiver := domain.NewArchiver(postRepo, 1*time.Minute)
// 	ctx, cancel := context.WithCancel(context.Background())
// 	defer cancel()
// 	go archiver.Run(ctx)

// 	// Initialize HTTP server
// 	handler := http.NewBoardHandler(boardService)
// 	router := http.NewRouter(handler)

// 	server := &http.Server{
// 		Addr:         fmt.Sprintf(":%d", *port),
// 		Handler:      router,
// 		ReadTimeout:  10 * time.Second,
// 		WriteTimeout: 10 * time.Second,
// 		IdleTimeout:  60 * time.Second,
// 	}

// 	// Graceful shutdown
// 	done := make(chan os.Signal, 1)
// 	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

// 	go func() {
// 		slog.Info("Starting server", "port", *port)
// 		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
// 			slog.Error("failed to start server", "error", err)
// 			os.Exit(1)
// 		}
// 	}()

// 	<-done
// 	slog.Info("Server stopped")

// 	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
// 	defer cancel()

// 	if err := server.Shutdown(ctx); err != nil {
// 		slog.Error("server shutdown failed", "error", err)
// 		os.Exit(1)
// 	}

// 	slog.Info("Server exited properly")
// }
