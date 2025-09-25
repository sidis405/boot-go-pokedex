package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/sidis405/pokedexcli/internal/pokecache"
)

type locationAreaResultsIndex struct {
	Count    int            `json:"count"`
	Next     string         `json:"next"`
	Previous string         `json:"previous"`
	Results  []locationArea `json:"results"`
}

type locationArea struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type locationAreaDetails struct {
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

func GetLocationAreaEncounters(areaName string, cache pokecache.Cache) []string {
	url := "https://pokeapi.co/api/v2/location-area/" + areaName
	details, err := apiCall[locationAreaDetails](url, cache)
	if err != nil {
		fmt.Println(fmt.Errorf("could not fetch location area encounters: %v", err))
		return []string{}
	}

	var encounters []string
	for _, encounter := range details.PokemonEncounters {
		encounters = append(encounters, encounter.Pokemon.Name)
	}

	return encounters
}

func GetLocationAreas(url string, cache pokecache.Cache) (locationAreas []string, next string, previous string) {
	pokePageResult, err := apiCall[locationAreaResultsIndex](url, cache)
	if err != nil {
		fmt.Println(fmt.Errorf("could not fetch location areas: %v", err))
		return []string{}, "", ""
	}

	var results []string
	for _, result := range pokePageResult.Results {
		results = append(results, result.Name)
	}

	return results, pokePageResult.Next, pokePageResult.Previous
}

func apiCall[T any](url string, cache pokecache.Cache) (T, error) {
	if cachedResult, found := cache.Get(url); found {
		return unmarshalData[T](cachedResult)
	}

	var zero T
	res, err := http.Get(url)
	if err != nil {
		return zero, err
	}
	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return zero, err
	}
	defer cache.Add(url, data)

	return unmarshalData[T](data)
}

func unmarshalData[T any](data []byte) (T, error) {
	var v T
	if err := json.Unmarshal(data, &v); err != nil {
		var zero T
		return zero, err
	}
	return v, nil
}
