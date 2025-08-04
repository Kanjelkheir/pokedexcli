package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Print("Pokedex > ")
	for scanner.Scan() {
		text := scanner.Text()

		if len(strings.Fields(text)) > 0 {
			command := strings.ToLower(strings.Fields(text)[0])
			comm, ok := commands[command]
			if !ok {
				fmt.Println("Unknown command. Type 'help' for available commands.")
			} else {
				err := comm.command()
				if err != nil {
					fmt.Println(err)
				}
			}
		}

		fmt.Print("Pokedex > ")
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "Error reading input:", err)
	}
}

func commandExit() error {
	fmt.Println("Closing the Pokedex...Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp() error {
	fmt.Println(`Welcome to the Pokedex!
Usage:

help: Displays a help message
exit: Exit the Pokedex`)
	return nil
}

type cliCommand struct {
	name        string
	description string
	command     func() error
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
}
