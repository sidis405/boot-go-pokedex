package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/sidis405/pokedexcli/internal/api"
	"github.com/sidis405/pokedexcli/internal/pokecache"
)

type Config struct {
	Next     string
	Previous string
	Cache    pokecache.Cache
}

type cliCommand struct {
	name        string
	description string
	callback    func(config *Config) error
}

var (
	registry map[string]cliCommand
	config   = Config{
		Next:     "https://pokeapi.co/api/v2/location-area?limit=20",
		Previous: "",
		Cache:    pokecache.NewCache(5 * time.Second),
	}
)

func main() {
	registerCommands()
	repl(os.Stdin)
}

func repl(in io.Reader) {
	sc := bufio.NewScanner(in)
	_ = commandHelp(&config)

	for {
		fmt.Print("Pokedex > ")
		sc.Scan()

		tokens := strings.Fields(strings.ToLower(sc.Text()))
		if len(tokens) == 0 {
			continue
		}
		runCommand(tokens[0])
	}
}

func commandExit(_ *Config) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(_ *Config) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()

	for _, k := range registry {
		fmt.Println(fmt.Sprintf("%s: %s", k.name, k.description))
	}

	return nil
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

func runCommand(command string) {
	cliCommand, ok := registry[command]
	if !ok {
		fmt.Println("unknown command")
		return
	}

	err := cliCommand.callback(&config)
	if err != nil {
		fmt.Println(fmt.Sprintf("Error running command %v: %v\n", command, err))
	}
}

func commandMap(config *Config) error {
	fetchAndPrintLocationAreas(config, config.Next)

	return nil
}

func commandMapB(config *Config) error {
	if config.Previous == "" {
		fmt.Println("you're on the first page")
		return nil
	}

	fetchAndPrintLocationAreas(config, config.Previous)

	return nil
}

func fetchAndPrintLocationAreas(config *Config, url string) {
	locationAreas, next, previous := api.GetLocationAreas(url, config.Cache)
	for _, locationArea := range locationAreas {
		fmt.Println(locationArea)
	}

	config.Next = next
	config.Previous = previous
}
