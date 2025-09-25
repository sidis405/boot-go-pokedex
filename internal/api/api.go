package api

import (
	"encoding/json"
	"fmt"
	"net/http"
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

func GetLocationAreas(url string) (locationAreas []string, next string, previous string) {
	pokePageResult, err := getLocationAreasResponse(url)
	if err != nil {
		fmt.Println(fmt.Errorf("could not fetch location areas: %v", err))
	}

	var results []string
	for _, result := range pokePageResult.Results {
		results = append(results, result.Name)
	}

	return results, pokePageResult.Next, pokePageResult.Previous
}

func getLocationAreasResponse(url string) (pageResult, error) {
	res, err := http.Get(url)
	if err != nil {
		return pageResult{}, err
	}
	defer res.Body.Close()

	var pokePageResult pageResult
	decoder := json.NewDecoder(res.Body)
	if err := decoder.Decode(&pokePageResult); err != nil {
		return pageResult{}, err
	}

	return pokePageResult, nil
}
