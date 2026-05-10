package api

import (
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/nichidori/pokedexcli/internal/pokecache"
)

type LocationAreasData struct {
	Next     string         `json:"next"`
	Previous string         `json:"previous"`
	Areas    []LocationArea `json:"results"`
}

type LocationArea struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

var cache = pokecache.NewCache(5 * time.Second)

func GetLocationAreas(url string) (LocationAreasData, error) {
	if url == "" {
		url = "https://pokeapi.co/api/v2/location-area/"
	}

	c, ok := cache.Get(url)
	if ok {
		var data LocationAreasData
		if err := json.Unmarshal(c, &data); err == nil {
			return data, nil
		}
	}

	res, err := http.Get(url)
	if err != nil {
		return LocationAreasData{}, err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return LocationAreasData{}, err
	}

	cache.Add(url, body)

	var data LocationAreasData
	if err := json.Unmarshal(body, &data); err != nil {
		return LocationAreasData{}, err
	}

	return data, nil
}
