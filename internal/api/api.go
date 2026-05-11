package api

import (
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/nichidori/pokedexcli/internal/pokecache"
)

type LocationAreasResponse struct {
	Next     string         `json:"next"`
	Previous string         `json:"previous"`
	Areas    []LocationArea `json:"results"`
}

type LocationArea struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

type LocationAreaResponse struct {
	Area              LocationArea       `json:"location"`
	PokemonEncounters []PokemonEncounter `json:"pokemon_encounters"`
}

type PokemonEncounter struct {
	Pokemon Pokemon `json:"pokemon"`
}

type Pokemon struct {
	Name string `json:"name"`
}

var cache = pokecache.NewCache(5 * time.Second)

func GetLocationAreas(url string) (LocationAreasResponse, error) {
	if url == "" {
		url = "https://pokeapi.co/api/v2/location-area/"
	}

	c, ok := cache.Get(url)
	if ok {
		var data LocationAreasResponse
		if err := json.Unmarshal(c, &data); err == nil {
			return data, nil
		}
	}

	res, err := http.Get(url)
	if err != nil {
		return LocationAreasResponse{}, err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return LocationAreasResponse{}, err
	}

	cache.Add(url, body)

	var data LocationAreasResponse
	if err := json.Unmarshal(body, &data); err != nil {
		return LocationAreasResponse{}, err
	}

	return data, nil
}

func GetLocationArea(name string) (LocationAreaResponse, error) {
	url := "https://pokeapi.co/api/v2/location-area/" + name

	c, ok := cache.Get(url)
	if ok {
		var data LocationAreaResponse
		if err := json.Unmarshal(c, &data); err == nil {
			return data, nil
		}
	}

	res, err := http.Get(url)
	if err != nil {
		return LocationAreaResponse{}, err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return LocationAreaResponse{}, err
	}

	cache.Add(url, body)

	var data LocationAreaResponse
	if err := json.Unmarshal(body, &data); err != nil {
		return LocationAreaResponse{}, err
	}

	return data, nil
}
