package main

import (
	"fmt"
	"math/rand"
	"os"
	"strings"

	"github.com/nichidori/pokedexcli/internal/pokeapi"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*config, []string) error
}

type config struct {
	Next     string
	Previous string
}

var supportedCommands map[string]cliCommand

var caughtPokemons = map[string]pokeapi.PokemonResponse{}

func cleanInput(text string) []string {
	return strings.Fields(strings.ToLower(strings.TrimSpace(text)))
}

func commandMap(c *config, args []string) error {
	data, err := pokeapi.GetLocationAreas(c.Next)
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

func commandMapb(c *config, args []string) error {
	if c.Previous == "" {
		fmt.Println("you're on the first page")
		return nil
	}
	data, err := pokeapi.GetLocationAreas(c.Previous)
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

func commandExplore(c *config, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("missing location area name as argument")
	}

	areaName := args[0]

	fmt.Printf("Exploring %s...\n", areaName)

	data, err := pokeapi.GetLocationArea(areaName)
	if err != nil {
		return err
	}

	fmt.Println("Found Pokemon:")

	for _, e := range data.PokemonEncounters {
		fmt.Printf("- %s\n", e.Pokemon.Name)
	}

	return nil
}

func commandCatch(c *config, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("missing Pokemon name as argument")
	}

	pokemonName := args[0]

	fmt.Printf("Throwing a Pokeball at %s...\n", pokemonName)

	data, err := pokeapi.GetPokemon(pokemonName)
	if err != nil {
		return err
	}

	fmt.Printf("BaseExperience: %v\n", data.BaseExperience)

	caught := rand.Intn(max(data.BaseExperience, 1)) < 60

	if caught {
		caughtPokemons[pokemonName] = data
		fmt.Printf("%s was caught!\n", pokemonName)
	} else {
		fmt.Printf("%s escaped!\n", pokemonName)
	}

	return nil
}

func commandInspect(c *config, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("missing Pokemon name as argument")
	}

	pokemonName := args[0]

	p, ok := caughtPokemons[pokemonName]
	if !ok {
		return fmt.Errorf("you have not caught that pokemon")
	}

	fmt.Printf("Name: %s\n", p.Name)
	fmt.Printf("Height: %d\n", p.Height)
	fmt.Printf("Weight: %d\n", p.Weight)

	fmt.Println("Stats:")
	for _, s := range p.Stats {
		fmt.Printf("  -%s: %d\n", s.Stat.Name, s.BaseStat)
	}

	fmt.Println("Types:")
	for _, t := range p.Types {
		fmt.Printf("  - %s\n", t.Type.Name)
	}

	return nil
}

func commandPokedex(c *config, args []string) error {
	fmt.Println("Your Pokedex:")

	for name := range caughtPokemons {
		fmt.Printf("  - %s\n", name)
	}

	return nil
}

func commandHelp(c *config, args []string) error {
	fmt.Print("Welcome to the Pokedex!\n")
	fmt.Print("Usage:\n\n")

	for _, c := range supportedCommands {
		fmt.Printf("%s: %s\n", c.name, c.description)
	}

	return nil
}

func commandExit(c *config, args []string) error {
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
		"explore": {
			name:        "explore",
			description: "List all Pokemons in a location area",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Catch a Pokemon and add it to the Pokedex",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Inspect a caught Pokemon data",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "List all caught Pokemons in the Pokedex",
			callback:    commandPokedex,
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
