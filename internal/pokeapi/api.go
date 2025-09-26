package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/sidis405/pokedexcli/internal/pokecache"
)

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
