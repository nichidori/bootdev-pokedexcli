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

type PokemonResponse struct {
	Pokemon        Pokemon
	BaseExperience int `json:"base_experience"`
}

var cache = pokecache.NewCache(5 * time.Second)

func getWithCache[T any](url string) (T, error) {
	var data T

	c, ok := cache.Get(url)
	if ok {
		if err := json.Unmarshal(c, &data); err == nil {
			return data, nil
		}
	}

	res, err := http.Get(url)
	if err != nil {
		return data, err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return data, err
	}

	cache.Add(url, body)

	if err := json.Unmarshal(body, &data); err != nil {
		return data, err
	}

	return data, nil
}

func GetLocationAreas(url string) (LocationAreasResponse, error) {
	if url == "" {
		url = "https://pokeapi.co/api/v2/location-area/"
	}

	return getWithCache[LocationAreasResponse](url)
}

func GetLocationArea(name string) (LocationAreaResponse, error) {
	url := "https://pokeapi.co/api/v2/location-area/" + name

	return getWithCache[LocationAreaResponse](url)
}

func GetPokemon(name string) (PokemonResponse, error) {
	url := "https://pokeapi.co/api/v2/pokemon/" + name

	return getWithCache[PokemonResponse](url)
}
