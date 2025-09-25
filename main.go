package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	for {
		fmt.Print("Pokedex > ")
		input := bufio.NewScanner(os.Stdin)
		input.Scan()

		tokens := cleanInput(strings.ToLower(input.Text()))
		fmt.Println("Your command was: " + tokens[0])
	}
}

func cleanInput(text string) []string {
	return strings.Fields(text)
}
