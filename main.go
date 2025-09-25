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
	callback    func(out io.Writer) error
}

var (
	registry map[string]cliCommand
	exitFunc = os.Exit
)

func main() {
	registerCommands()
	repl(os.Stdin, os.Stdout)
}

func repl(in io.Reader, out io.Writer) {
	sc := bufio.NewScanner(in)
	_ = commandHelp(out)

	for {
		fmt.Fprint(out, "Pokedex > ")
		sc.Scan()

		tokens := cleanInput(strings.ToLower(sc.Text()))
		if len(tokens) == 0 {
			continue
		}
		runCommand(out, tokens[0])
	}
}

func cleanInput(text string) []string {
	return strings.Fields(text)
}

func commandExit(out io.Writer) error {
	fmt.Fprintln(out, "Closing the Pokedex... Goodbye!")
	exitFunc(0)
	return nil
}

func commandHelp(out io.Writer) error {
	fmt.Fprintln(out, "Welcome to the Pokedex!")
	fmt.Fprintln(out, "Usage:")
	fmt.Fprintln(out)

	keys := make([]string, 0, len(registry))
	for k := range registry {
		keys = append(keys, k)
	}

	sort.Strings(keys)

	for _, k := range keys {
		cmd := registry[k]
		fmt.Fprintf(out, "%s: %s\n", cmd.name, cmd.description)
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

func runCommand(out io.Writer, command string) {
	cliCommand, ok := registry[command]
	if !ok {
		fmt.Fprintln(out, "unknown command")
		return
	}

	cliCommand.callback(out)
}
