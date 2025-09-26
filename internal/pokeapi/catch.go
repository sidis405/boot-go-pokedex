package pokeapi

import (
	"github.com/sidis405/pokedexcli/internal/pokecache"
)

type Pokemon struct {
	ID             int    `json:"id"`
	Name           string `json:"name"`
	BaseExperience int    `json:"base_experience"`
	Species        struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"species"`
}

func GetPokemonInfo(name string, cache pokecache.Cache) (Pokemon, error) {
	url := "https://pokeapi.co/api/v2/pokemon/" + name
	pokemon, err := apiCall[Pokemon](url, cache)
	if err != nil {
		return Pokemon{}, err
	}

	return pokemon, nil
}
