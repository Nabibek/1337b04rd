package rickmorty

import (
	"net/http"
)

type Character struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Image string `json:"image"`
}

type Client struct {
	baseURL    string
	httpClient *http.Client
	totalChars int
}

