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

type CharacterAdapter struct {
	allIDs     []int
	currentIdx int
}

func NewCharacterAdapter() *CharacterAdapter {
	ids := make([]int, 826)
	for i := 0; i < 826; i++ {
		ids[i] = i + 1
	}
	rand.Shuffle(len(ids), func(i, j int) {
		ids[i], ids[j] = ids[j], ids[i]
	})

	return &CharacterAdapter{
		allIDs:     ids,
		currentIdx: 0,
	}
}

func (c *CharacterAdapter) GetCharacter(id int) domain.Character {
	// If ID is 0, use random logic
	if id == 0 {
		if c.currentIdx >= len(c.allIDs) {
			rand.Shuffle(len(c.allIDs), func(i, j int) {
				c.allIDs[i], c.allIDs[j] = c.allIDs[j], c.allIDs[i]
			})
			c.currentIdx = 0
		}

		id = c.allIDs[c.currentIdx]
		c.currentIdx++
	}

	// Calculate which page the character is on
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
