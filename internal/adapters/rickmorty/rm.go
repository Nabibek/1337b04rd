package rickmorty

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"math/rand"
	"strconv"
)
type Client struct {
	baseURL    string
	httpClient *http.Client
	totalChars int
}

type APIResponse struct {
	Results []Character `json:"results"`
}

type Character struct {
	ID     int `json:"id"`
	Name   string `json:"name"`
	Image  string `json:"image"`
}

func GetCharacter() {
	randnum := rand.Intn(826)+1
	page := (randnum-1)/20 + 1
	url := "https://rickandmortyapi.com/api/character/?page=" + strconv.Itoa(page)

	resp, err := http.Get(url)
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()

	var data APIResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		log.Fatal(err)
	}

	for _, char := range data.Results {
		if char.ID == randnum {
			fmt.Printf("id %d\n", char.ID)
			fmt.Printf("🧑 Name: %s\n", char.Name)
			fmt.Printf("🖼️  Image: %s\n\n", char.Image)
		}
	}
}

