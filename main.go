package main

import (
	"bufio"
	"fmt"
	"io"
	"math/rand"
	"os"
	"strings"
	"time"

	"github.com/sidis405/pokedexcli/internal/pokeapi"
	"github.com/sidis405/pokedexcli/internal/pokecache"
)

type Config struct {
	Next     string
	Previous string
	Cache    pokecache.Cache
	Pokedex  map[string]pokeapi.Pokemon
}

type cliCommand struct {
	name        string
	description string
	callback    func(config *Config, params []string) error
}

var (
	registry map[string]cliCommand
	config   = Config{
		Next:     "https://pokeapi.co/api/v2/location-area?limit=20",
		Previous: "",
		Cache:    pokecache.NewCache(5 * time.Second),
		Pokedex:  map[string]pokeapi.Pokemon{},
	}
)

func main() {
	registerCommands()
	repl(os.Stdin)
}

func repl(in io.Reader) {
	sc := bufio.NewScanner(in)
	_ = commandHelp(&config, []string{})

	for {
		fmt.Print("Pokedex > ")
		sc.Scan()

		tokens := strings.Fields(strings.ToLower(sc.Text()))
		if len(tokens) == 0 {
			continue
		}
		runCommand(tokens[0], tokens[1:])
	}
}

func registerCommands() {
	registry = map[string]cliCommand{
		"map": {
			name:        "map",
			description: "Display location areas fwd",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Display location areas backwards",
			callback:    commandMapB,
		},
		"explore": {
			name:        "explore",
			description: "Explore a specified area: explore area-name-here",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Catch a specific pokemon: catch pikachu",
			callback:    commandCatch,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
	}
}

func runCommand(command string, params []string) {
	cliCommand, ok := registry[command]
	if !ok {
		fmt.Println("unknown command")
		return
	}

	err := cliCommand.callback(&config, params)
	if err != nil {
		fmt.Println(fmt.Sprintf("Error running command %v: %v\n", command, err))
	}
}

func commandExit(_ *Config, _ []string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(_ *Config, _ []string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()

	for _, k := range registry {
		fmt.Println(fmt.Sprintf("%s: %s", k.name, k.description))
	}

	return nil
}

// `Explore` functionalities

func commandExplore(config *Config, params []string) error {
	if len(params) == 0 {
		fmt.Println("please specify an area name")
		return nil
	}
	encounters := pokeapi.GetLocationAreaEncounters(params[0], config.Cache)
	for _, encounter := range encounters {
		fmt.Println("- ", encounter)
	}

	return nil
}

func commandCatch(_ *Config, params []string) error {
	if len(params) == 0 {
		fmt.Println("please specify a pokemon")
		return nil
	}

	pokemon, err := pokeapi.GetPokemonInfo(params[0], config.Cache)
	if err != nil {
		fmt.Printf("error %q\n", err)
		return err
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", pokemon.Species.Name)

	if canCatch(pokemon.BaseExperience) {

		fmt.Printf("%s was caught!\n", pokemon.Species.Name)

		config.Pokedex[pokemon.Name] = pokemon
		return nil
	}

	fmt.Println(fmt.Sprintf("%s escaped", pokemon.Species.Name))

	return nil
}

func canCatch(baseExperience int) bool {
	k := 46.0
	p := k / float64(baseExperience)
	if p > 1.0 {
		p = 1.0
	}
	return rand.Float64() < p
}

func commandMap(config *Config, _ []string) error {
	fetchAndPrintLocationAreas(config, config.Next)

	return nil
}

func commandMapB(config *Config, _ []string) error {
	if config.Previous == "" {
		fmt.Println("you're on the first page")
		return nil
	}

	fetchAndPrintLocationAreas(config, config.Previous)

	return nil
}

func fetchAndPrintLocationAreas(config *Config, url string) {
	locationAreas, next, previous := pokeapi.GetLocationAreas(url, config.Cache)
	for _, locationArea := range locationAreas {
		fmt.Println(locationArea)
	}

	config.Next = next
	config.Previous = previous
}
