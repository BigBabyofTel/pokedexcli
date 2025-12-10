package main

import (
	"bufio"
	"errors"
	"fmt"
	"math/rand"
	"os"
	"pokedexcli/internal"
	"strings"
	"time"
)

// structs
type config struct {
	pokeapiClient internal.Client
	Next          *string
	Previous      *string
	Pokedex       map[string]internal.Pokemon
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
func commandExit(_ *config, _ ...string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(_ *config, _ ...string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()
	fmt.Println("help: Displays a help message")
	fmt.Println("exit: Exit the Pokedex")
	fmt.Println("map: Display locations")
	fmt.Println("mapb: Display previous locations")
	fmt.Println("explore <location>: Explore a location")
	fmt.Println("catch <pokemon>: Catch a pokemon")
	fmt.Println("inspect <pokemon>: Inspect a caught pokemon")
	fmt.Println("pokedex: Check caught pokemon")
	return nil
}

func commandMap(cfg *config, _ ...string) error {
	areas, err := cfg.pokeapiClient.ListLocations(cfg.Next)
	if err != nil {
		return err
	}

	cfg.Next = areas.Next
	cfg.Previous = areas.Previous

	for _, area := range areas.Results {
		fmt.Println(area.Name)
	}

	return nil
}

func commandMapb(cfg *config, _ ...string) error {
	if cfg.Previous == nil {
		return errors.New("you're on the first page")
	}

	areas, err := cfg.pokeapiClient.ListLocations(cfg.Previous)
	if err != nil {
		return err
	}

	cfg.Next = areas.Next
	cfg.Previous = areas.Previous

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

	pokemon, err := cfg.pokeapiClient.GetLocation(location)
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

func commandCatch(cfg *config, args ...string) error {
	if len(args) != 1 {
		return errors.New("you must provide a pokemon name")
	}

	name := args[0]

	pokemon, err := cfg.pokeapiClient.GetPokemon(name)
	if err != nil {
		return err
	}
	experience := pokemon.BaseExperience
	res := rand.Intn(experience + 1)

	fmt.Printf("Throwing a Pokeball at %s...\n", pokemon.Name)
	if res > 50 {
		fmt.Printf("%s escaped!\n", pokemon.Name)
		return nil
	}

	fmt.Printf("%s was caught!\n", pokemon.Name)

	cfg.Pokedex[pokemon.Name] = pokemon
	return nil
}

func commandInspect(cfg *config, args ...string) error {
	if len(args) != 1 {
		return errors.New("you must provide a pokemon name")
	}

	name := args[0]
	pokemon := cfg.Pokedex[name]
	pkmnTypes := cfg.Pokedex[name].Types

	if pokemon.Name != name {
		fmt.Println("you have not caught that pokemon")
	} else {
		fmt.Printf("Name: %s \n", pokemon.Name)
		fmt.Printf("Height: %d \n", pokemon.Height)
		fmt.Printf("Weight: %d \n", pokemon.Weight)
		fmt.Println("Stats: ")
		for _, stat := range pokemon.Stats {
			fmt.Printf("  -%s : %d \n", stat.Stat.Name, stat.BaseStat)
		}
		fmt.Println("Types:")
		for _, pkmnType := range pkmnTypes {
			fmt.Println("  -" + pkmnType.Type.Name)
		}
	}

	return nil
}

func commandPokedex(cfg *config, _ ...string) error {
	if cfg.Pokedex == nil {
		return errors.New("there are no pokemon in the pokedex")
	}

	pokemon := cfg.Pokedex

	for _, v := range pokemon {
		fmt.Print("  - " + v.Name + "\n")
	}
	return nil
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	pokeClient := internal.NewClient(5*time.Second, 5*time.Minute)
	cfg := &config{
		Pokedex:       map[string]internal.Pokemon{},
		pokeapiClient: pokeClient,
	}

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
		"catch": {
			name:        "catch",
			description: "Catch pokemon (usage: catch <pokemon-name>)",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Inspect pokemon that have been caught (usage: inspect <pokemon-name>)",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "Check the pokemon you have caught",
			callback:    commandPokedex,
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
		var args []string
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
			_, err := fmt.Fprintln(os.Stderr, "Error reading input:", err)
			if err != nil {
				return
			}
		}
	}
}
