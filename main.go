package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"pokedexcli/internal"
	"strings"
)

// structs
type config struct {
	Next     string
	Previous string
}

type command struct {
	name        string
	description string
	callback    func(*config, ...string) error
}

func cleanInput(text string) []string {
	return strings.Fields(strings.ToLower(text))
}

// command functions
func commandExit(cfg *config, args ...string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(cfg *config, args ...string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()
	fmt.Println("help: Displays a help message")
	fmt.Println("exit: Exit the Pokedex")
	return nil
}

func commandMap(cfg *config, args ...string) error {
	var url string
	if cfg.Next != "" {
		url = cfg.Next
	} else {
		url = "https://pokeapi.co/api/v2/location-area/"
	}

	areas, err := internal.GetLocationAreas(url)
	if err != nil {
		return fmt.Errorf("could not retrieve location areas: %v", err)
	}

	// this is where the data is saved into the config struct
	if areas != nil {
		cfg.Next = *areas.Next
	} else {
		cfg.Next = ""
	}
	if areas.Previous != nil {
		cfg.Previous = *areas.Previous
	} else {
		cfg.Previous = ""
	}

	for _, area := range areas.Results {
		fmt.Println(area.Name)
	}

	return nil
}

func commandMapb(cfg *config, args ...string) error {
	if cfg.Previous == "" {
		fmt.Println("you're on the first page")
		return nil
	}

	areas, err := internal.GetLocationAreas(cfg.Previous)
	if err != nil {
		return fmt.Errorf("could not retrieve location areas: %v", err)
	}

	if areas.Next != nil {
		cfg.Next = *areas.Next
	} else {
		cfg.Next = ""
	}
	if areas.Previous != nil {
		cfg.Previous = *areas.Previous
	} else {
		cfg.Previous = ""
	}

	for _, area := range areas.Results {
		fmt.Println(area.Name)
	}

	return nil
}

func commandExplore(cfg *config, args ...string) error {
	if len(args) < 1 {
		return errors.New("please provide a location to explore (usage: explore <location-name>)")
	}

	location := args[0]
	url := "https://pokeapi.co/api/v2/location-area/" + location

	pokemon, err := internal.GetPokemonByLocation(url, location)
	if err != nil {
		return fmt.Errorf("could not retrieve pokemon for location %s: %v", location, err)
	}

	if len(pokemon.PokemonEncounters) == 0 {
		fmt.Printf("No pokemon found at location: %s\n", location)
		return nil
	}

	fmt.Printf("Exploring %s... Found Pokemon:\n", location)
	for _, encounter := range pokemon.PokemonEncounters {
		fmt.Printf(" - %s\n", encounter.Pokemon.Name)
	}

	return nil
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	cfg := &config{}
	/*
	   can I add a generic here to accept a new cli type
	   that has an additional param that doesnt affect the others
	*/
	commands := map[string]command{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "How to use Pokedex",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Display next locations",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Display previous locations",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore",
			description: "Explore a location (usage: explore <location-name>)",
			callback:    commandExplore,
		},
	}

	for {

		fmt.Print("Pokedex > ")

		if !scanner.Scan() {
			break
		}

		input := scanner.Text()
		words := cleanInput(input)

		if len(words) == 0 {
			continue
		}

		commandName := words[0]
		args := []string{}
		if len(words) > 1 {
			args = words[1:]
		}

		if cmd, exists := commands[commandName]; exists {
			err := cmd.callback(cfg, args...)
			if err != nil {
				fmt.Printf("Error: %v\n", err)
			}
		} else {
			fmt.Printf("Unknown command: %s\n", commandName)
			fmt.Println("Type 'help' for available commands.")
		}

		if err := scanner.Err(); err != nil {
			fmt.Fprintln(os.Stderr, "Error reading input:", err)
		}
	}
}
