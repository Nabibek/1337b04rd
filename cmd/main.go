package main

import (
	"1337b04rd/internal/adapters/db"
	"1337b04rd/internal/adapters/handler"
	"1337b04rd/internal/adapters/rickmorty"
	"1337b04rd/internal/adapters/s3"
	"1337b04rd/internal/config"
	"1337b04rd/internal/core/service"
	"1337b04rd/pkg/logger"
	"1337b04rd/pkg/session"
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	err := config.LoadEnvFile(".env")
	if err != nil {
		log.Fatal(err)
	}

	port := os.Getenv("PORT")
	if port == "" {
		log.Fatal("PORT value is not assigned")
		return
	}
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

	fmt.Println("Server starting on http://localhost:" + port)
	http.ListenAndServe(":"+port, router)
}
