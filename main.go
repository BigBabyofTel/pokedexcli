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
type cliCommand struct {
	name        string
	description string
	callback    func(*config) error
}

type config struct {
	Next     string
	Previous string
}

func cleanInput(text string) []string {
	input := strings.ToLower(text)
	newInput := strings.Fields(input)
	return newInput
}

// command functions
func commandExit(cfg *config) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(cfg *config) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()
	fmt.Println("help: Displays a help message")
	fmt.Println("exit: Exit the Pokedex")
	return nil
}

func commandMap(cfg *config) error {
	var url string
	if cfg.Next != "" {
		url = cfg.Next
	} else {
		url = "https://pokeapi.co/api/v2/location-area/"
	}

	areas, err := internal.GetLocationAreas(url)
	if err != nil {
		return errors.New("could not retrieve data from cache")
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

func commandMapb(cfg *config) error {
	if cfg.Previous == "" {
		fmt.Println("you're on the first page")
		return nil
	}

	areas, err := internal.GetLocationAreas(cfg.Previous)
	if err != nil {
		return err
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

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	cfg := &config{}

	commands := map[string]cliCommand{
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
			description: "What are the locations",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Previous locations",
			callback:    commandMapb,
		},
	}

	for {

		fmt.Print("Pokedex > ")

		if !scanner.Scan() {
			break
		}

		input := scanner.Text()
		cleanInput := cleanInput(input)

		if len(cleanInput) > 0 {
			firstWord := cleanInput[0]
			fmt.Printf("Your command was: %s\n", firstWord)
		}

		commandName := cleanInput[0]

		if command, exists := commands[commandName]; exists {
			err := command.callback(cfg)
			if err != nil {
				fmt.Printf("Error executing command: %v\n", err)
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
