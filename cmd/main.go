package main

import (
	router "1337b04rd/internal/adapters/http"
	"1337b04rd/internal/adapters/db"
	"1337b04rd/internal/adapters/s3"
	"bufio"
	"fmt"
	"net/http"
	"os"
	"strings"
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
	_ = db.InitDB()
	s3.InitMinio()
	defer db.DB.Close()
	
	router := router.NewRouter()

	fmt.Println("Server starting on http://localhost:" + port)
	http.ListenAndServe(":"+port, router)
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
