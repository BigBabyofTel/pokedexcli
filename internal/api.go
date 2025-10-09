package internal

import (
	"encoding/json"
	"io"
	"net/http"
)

var pokeCache = NewCache()

// get location structs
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

// getPokemon structs
type PokemonAtLocation struct {
	PokemonEncounters []PokemonEncounter `json:"pokemon_encounters"`
}

type PokemonEncounter struct {
	Pokemon namedAPIResource `json:"pokemon"` // Single object, not slice
}

func GetPokemonByLocation(url, location string) (*PokemonAtLocation, error) {
	if url == "" {
		url = "https://pokeapi.co/api/v2/location-area/" + location
	}

	// Try to get from cache first
	if cached, found := pokeCache.Get(url); found {
		var pokemon PokemonAtLocation
		if err := json.Unmarshal(cached, &pokemon); err == nil {
			return &pokemon, nil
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

	var pokemon PokemonAtLocation
	if err := json.Unmarshal(body, &pokemon); err != nil {
		return nil, err
	}

	cachedData, err := json.Marshal(pokemon)
	if err == nil {
		pokeCache.Add(url, cachedData)
	}
	return &pokemon, nil
}
