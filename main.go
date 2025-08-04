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
				comm.command(cfg, cache)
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
func commandExit(cfg *Config, cache *pokecache.Cache) error {
	fmt.Println("Closing the Pokedex...Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(cfg *Config, cache *pokecache.Cache) error {
	fmt.Println(`Welcome to the Pokedex!
Usage:

help: Displays a help message
exit: Exit the Pokedex
map: Displays the next 20 locations
mapb: Displays the previous 20 locations`)
	return nil
}

func commandMap(cfg *Config, cache *pokecache.Cache) error {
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

func commandMapb(cfg *Config, cache *pokecache.Cache) error {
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
	endpoint := fmt.Sprintf("https://pokeapi.co/api/v2/pokemon/?limit=20&name=%s", name)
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
	}
}
