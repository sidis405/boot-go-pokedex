package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
)

type cliCommand struct {
	name        string
	description string
	callback    func() error
}

var (
	registry map[string]cliCommand
	exitFunc = os.Exit
)

func main() {
	registerCommands()
	repl(os.Stdout)
}

func repl(in io.Reader) {
	sc := bufio.NewScanner(in)
	_ = commandHelp()

	for {
		fmt.Print("Pokedex > ")
		sc.Scan()

		tokens := cleanInput(strings.ToLower(sc.Text()))
		if len(tokens) == 0 {
			continue
		}
		runCommand(tokens[0])
	}
}

func cleanInput(text string) []string {
	return strings.Fields(text)
}

func commandExit() error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	exitFunc(0)
	return nil
}

func commandHelp() error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()

	keys := make([]string, 0, len(registry))
	for k := range registry {
		keys = append(keys, k)
	}

	sort.Strings(keys)

	for _, k := range keys {
		cmd := registry[k]
		fmt.Println(fmt.Sprintf("%s: %s", cmd.name, cmd.description))
	}

	return nil
}

func registerCommands() {
	registry = map[string]cliCommand{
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

	err := cliCommand.callback()
	if err != nil {
		fmt.Println(fmt.Sprintf("Error running command %v: %v\n", command, err))
	}
}
