package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/sidis405/pokedexcli/internal/pokecache"
)

type pageResult struct {
	Count    int      `json:"count"`
	Next     string   `json:"next"`
	Previous string   `json:"previous"`
	Results  []result `json:"results"`
}

type result struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

func GetLocationAreas(url string, cache pokecache.Cache) (locationAreas []string, next string, previous string) {
	pokePageResult, err := getLocationAreasResponse(url, cache)
	if err != nil {
		fmt.Println(fmt.Errorf("could not fetch location areas: %v", err))
	}

	var results []string
	for _, result := range pokePageResult.Results {
		results = append(results, result.Name)
	}

	return results, pokePageResult.Next, pokePageResult.Previous
}

func getLocationAreasResponse(url string, cache pokecache.Cache) (pageResult, error) {
	if cachedResult, found := cache.Get(url); found {
		return unmarshalData(cachedResult)
	}

	res, err := http.Get(url)
	if err != nil {
		return pageResult{}, err
	}
	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return pageResult{}, err
	}
	defer cache.Add(url, data)

	return unmarshalData(data)
}

func unmarshalData(data []byte) (pageResult, error) {
	var pokePageResult pageResult
	if err := json.Unmarshal(data, &pokePageResult); err != nil {
		return pageResult{}, err
	}
	return pokePageResult, nil
}
