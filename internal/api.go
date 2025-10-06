package internal

import (
	"encoding/json"
	"io"
	"net/http"
)

var pokeCache = NewCache()

type LocationAreasResp struct {
	Count    int                `json:"count"`
	Next     *string            `json:"next"`
	Previous *string            `json:"previous"`
	Results  []namedAPIResource `json:"results"`
}

type namedAPIResource struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

func GetLocationAreas(url string) (*LocationAreasResp, error) {

	if url == "" {
		url = "https://pokeapi.co/api/v2/location-area/"
	}

	// Try to get from cache first
	if cached, found := pokeCache.Get(url); found {
		var areas LocationAreasResp
		if err := json.Unmarshal(cached, &areas); err == nil {
			return &areas, nil
		}
		// If unmarshal fails, fall through to fetch
	}

	res, err := http.Get(url)
	if err != nil {
		return nil, err
	}

	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	var areas LocationAreasResp
	if err := json.Unmarshal(body, &areas); err != nil {
		return nil, err
	}

	cachedData, err := json.Marshal(areas)
	if err == nil {
		pokeCache.Add(url, cachedData)
	}

	return &areas, nil
}
