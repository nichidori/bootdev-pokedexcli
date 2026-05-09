package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/nichidori/pokedexcli/internal/api"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*config) error
}

type config struct {
	Next     string
	Previous string
}

var supportedCommands map[string]cliCommand

func cleanInput(text string) []string {
	return strings.Fields(strings.ToLower(strings.TrimSpace(text)))
}

func commandMap(c *config) error {
	data, err := api.GetLocationAreas(c.Next)
	if err != nil {
		return err
	}

	for _, a := range data.Areas {
		fmt.Println(a.Name)
	}

	c.Next = data.Next
	c.Previous = data.Previous

	return nil
}

func commandMapb(c *config) error {
	if c.Previous == "" {
		fmt.Println("you're on the first page")
		return nil
	}
	data, err := api.GetLocationAreas(c.Previous)
	if err != nil {
		return err
	}

	for _, a := range data.Areas {
		fmt.Println(a.Name)
	}

	c.Next = data.Next
	c.Previous = data.Previous

	return nil
}

func commandHelp(c *config) error {
	fmt.Print("Welcome to the Pokedex!\n")
	fmt.Print("Usage:\n\n")

	for _, c := range supportedCommands {
		fmt.Printf("%s: %s\n", c.name, c.description)
	}

	return nil
}

func commandExit(c *config) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func init() {
	supportedCommands = map[string]cliCommand{
		"map": {
			name:        "map",
			description: "List next location areas",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "List previous location areas",
			callback:    commandMapb,
		},
		"help": {
			name:        "help",
			description: "Display a help message",
			callback:    commandHelp,
		},
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
	}
}
