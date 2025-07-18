package main

import (
	"1337b04rd/internal/config"
	"1337b04rd/internal/adapters/db"
	router "1337b04rd/internal/adapters/http"
	"1337b04rd/internal/adapters/s3"
	"fmt"
	"net/http"
	"os"
)

func main() {
	err := config.LoadEnvFile(".env")
	if err != nil {
		fmt.Println(err)
	}

	port := os.Getenv("PORT")
	if port == "" {
		fmt.Println("PORT value is not assigned")
	}
	repo := db.InitDB()
	s3.InitMinio()
	defer repo.Close()

	router := router.NewRouter()

	fmt.Println("Server starting on http://localhost:" + port)
	http.ListenAndServe(":"+port, router)
}
