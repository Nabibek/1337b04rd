package rickmorty

import (
	"1337b04rd/internal/core/domain"
	"encoding/json"
	"log"
	"math/rand"
	"net/http"
	"strconv"
)

type APIResponse struct {
	Results []domain.Character `json:"results"`
}

type CharacterAdapter struct{}

func NewCharacterAdapter() *CharacterAdapter {
	return &CharacterAdapter{}
}

// 0 to get random character, from 1 to 826 to get character by ID
func (c *CharacterAdapter) GetRandomCharacter(n int) domain.Character {
	randnum := rand.Intn(826) + 1
	var id int
	if n == 0 {
		id = randnum
	} else {
		id = n
	}
	page := (id-1)/20 + 1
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
		if char.ID == id {
			return domain.Character{
				ID:    char.ID,
				Name:  char.Name,
				Image: char.Image,
			}
		}
	}
	log.Printf("Character with ID %d not found on page %d", id, page)
	return domain.Character{}
}
