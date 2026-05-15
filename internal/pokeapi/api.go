package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/nichidori/pokedexcli/internal/pokecache"
)

type LocationAreasResponse struct {
	Next     string     `json:"next"`
	Previous string     `json:"previous"`
	Areas    []Resource `json:"results"`
}

type LocationAreaResponse struct {
	Area              Resource           `json:"location"`
	PokemonEncounters []PokemonEncounter `json:"pokemon_encounters"`
}

type PokemonEncounter struct {
	Pokemon Resource `json:"pokemon"`
}

type PokemonResponse struct {
	Name           string `json:"name"`
	BaseExperience int    `json:"base_experience"`
	Height         int    `json:"height"`
	Weight         int    `json:"weight"`
	Stats          []Stat `json:"stats"`
	Types          []Type `json:"types"`
}

type Stat struct {
	BaseStat int      `json:"base_stat"`
	Stat     Resource `json:"stat"`
}

type Type struct {
	Slot int      `json:"slot"`
	Type Resource `json:"type"`
}

type Resource struct {
	Name string `json:"name"`
	Url  string `json:"url"`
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

	resp, err := http.Get(url)
	if err != nil {
		return data, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return data, err
	}

	if resp.StatusCode != http.StatusOK {
		return data, fmt.Errorf("Request failed: %s", resp.Status)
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
