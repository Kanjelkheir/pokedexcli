package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/kanjelkheir/pokedexcli/internal/pokecache"
)

type Data struct {
	Count    int    `json:"count"`
	Next     string `json:"next"`
	Previous string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

// Structs for Explore command
type EncounterMethod struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type Version struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type VersionDetail struct {
	Rate            int             `json:"rate"`
	Version         Version         `json:"version"`
}

type EncounterMethodRate struct {
	EncounterMethod   EncounterMethod   `json:"encounter_method"`
	VersionDetails    []VersionDetail   `json:"version_details"`
}

type LocationArea struct {
	EncounterMethodRates []EncounterMethodRate `json:"encounter_method_rates"`
	GameIndex            int                   `json:"game_index"`
	ID                   int                   `json:"id"`
	Location             struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"location"`
	Name              string              `json:"name"`
	Names             []struct {
		Language struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"language"`
		Name string `json:"name"`
	} `json:"names"`
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"pokemon"`
		VersionDetails []struct {
			EncounterDetails []struct {
				Chance          int           `json:"chance"`
				ConditionValues []interface{} `json:"condition_values"`
				MaxLevel        int           `json:"max_level"`
				Method          EncounterMethod `json:"method"`
				MinLevel        int           `json:"min_level"`
			} `json:"encounter_details"`
			MaxChance int     `json:"max_chance"`
			Version   Version `json:"version"`
		} `json:"version_details"`
	} `json:"pokemon_encounters"`
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	cache := pokecache.NewCache(time.Second * 6, nil)

	cfg := &Config{} // Initialize Config

	fmt.Print("Pokedex > ")
	for scanner.Scan() {
		text := scanner.Text()

		if len(strings.Fields(text)) > 0 {
			command := strings.ToLower(strings.Fields(text)[0])
			comm, ok := commands[command]
			if !ok {
				fmt.Println("Unknown command. Type 'help' for available commands.")
			} else {
				// Split the input to get the command and any arguments
				args := strings.Fields(text)
				if len(args) > 1 {
					comm.command(cfg, cache, args[1]) // Pass the argument to the command
				} else {
					comm.command(cfg, cache, "") // Pass an empty string if no argument is provided
				}
			}
		}

		fmt.Print("Pokedex > ")
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "Error reading input:", err)
	}
}

type Config struct {
	next     string
	previous string
}

// Modify command functions to accept *Config
func commandExit(cfg *Config, cache *pokecache.Cache, arg string) error {
	fmt.Println("Closing the Pokedex...Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(cfg *Config, cache *pokecache.Cache, arg string) error {
	fmt.Println(`Welcome to the Pokedex!
Usage:

help: Displays a help message
exit: Exit the Pokedex
map: Displays the next 20 locations
mapb: Displays the previous 20 locations
explore [location_name]: Explore the pokemons in a specific location`)
	return nil
}

func commandMap(cfg *Config, cache *pokecache.Cache, arg string) error {
	endpoint := "https://pokeapi.co/api/v2/location/"
	if cfg.next != "" {
		endpoint = cfg.next
	}

	// check if the endpoint is existing in the cache
	body, ok := cache.Get(endpoint)
	if ok {
		var data Data
		if err := json.Unmarshal(body, &data); err != nil {
			return fmt.Errorf("Error unmarshaling JSON: %v", err)
		}

		fmt.Println("Locations:")
		for _, result := range data.Results {
			fmt.Printf("  - %s\n", result.Name)
		}

		cfg.next = data.Next
		cfg.previous = data.Previous

		return nil	
	}
	res, err := http.Get(endpoint)
	if err != nil {
		return fmt.Errorf("Network error: %v", err)
	}
	defer res.Body.Close()

	bytes, err := io.ReadAll(res.Body)
	// store the bytes in the cache hash map
	if err != nil {
		return fmt.Errorf("Error reading response body: %v", err)
	}

	cache.Add(endpoint, bytes)

	var data Data
	if err := json.Unmarshal(bytes, &data); err != nil {
		return fmt.Errorf("Error unmarshaling JSON: %v", err)
	}

	fmt.Println("Locations:")
	for _, result := range data.Results {
		fmt.Printf("  - %s\n", result.Name)
	}

	cfg.next = data.Next
	cfg.previous = data.Previous

	return nil
}

func commandMapb(cfg *Config, cache *pokecache.Cache, arg string) error {
	if cfg.previous == "" {
		return fmt.Errorf("No previous locations to display")
	}

	res, err := http.Get(cfg.previous)
	if err != nil {
		return fmt.Errorf("Network error: %v", err)
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return fmt.Errorf("Error reading response body: %v", err)
	}

	var data Data
	err = json.Unmarshal(body, &data)
	if err != nil {
		return fmt.Errorf("Error unmarshaling JSON: %v", err)
	}

	fmt.Println("Locations:")
	for _, result := range data.Results {
		fmt.Printf("  - %s\n", result.Name)
	}

	cfg.next = data.Next
	cfg.previous = data.Previous

	return nil
}

func commandExplore(cfg *Config, cache *pokecache.Cache, name string) error {
	if name == "" {
		return fmt.Errorf("Please provide a location name")
	}
	endpoint := fmt.Sprintf("https://pokeapi.co/api/v2/location-area/%s", name)

	// Check if the endpoint is in the cache
	body, ok := cache.Get(endpoint)
	if ok {
		var locationArea LocationArea
		if err := json.Unmarshal(body, &locationArea); err != nil {
			return fmt.Errorf("Error unmarshaling JSON: %v", err)
		}

		fmt.Printf("Pokemon encounters in %s:\n", locationArea.Name)
		for _, encounter := range locationArea.PokemonEncounters {
			fmt.Printf("  - %s\n", encounter.Pokemon.Name)
		}
		return nil
	}

	res, err := http.Get(endpoint)
	if err != nil {
		return fmt.Errorf("Network error: %v", err)
	}
	defer res.Body.Close()

	bytes, err := io.ReadAll(res.Body)
	if err != nil {
		return fmt.Errorf("Error reading response body: %v", err)
	}

	// Add to cache
	cache.Add(endpoint, bytes)

	var locationArea LocationArea
	if err := json.Unmarshal(bytes, &locationArea); err != nil {
		return fmt.Errorf("Error unmarshaling JSON: %v", err)
	}

	fmt.Printf("Pokemon encounters in %s:\n", locationArea.Name)
	for _, encounter := range locationArea.PokemonEncounters {
		fmt.Printf("  - %s\n", encounter.Pokemon.Name)
	}

	return nil
}

type cliCommand struct {
	name        string
	description string
	command     func(*Config, *pokecache.Cache, string) error // Changed command func signature
}

var commands = map[string]cliCommand{
	"exit": {
		name:        "exit",
		description: "Exit the Pokedex",
		command:     commandExit,
	},
	"help": {
		name:        "help",
		description: "Displays a help message",
		command:     commandHelp,
	},
	"map": {
		name: "map",
		description: "Displays the next 20 locations",
		command: commandMap,
	},
	"mapb": {
		name: "mapb",
		description: "Displays the previous 20 locations",
		command: commandMapb,
	},
	"explore": {
		name: "explore",
		description: "Explore the Pokemons listed in a specific location",
		command: commandExplore,
	},
}
