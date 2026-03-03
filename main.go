package main

import (
	"bufio"
	"fmt"
	"os"
	"pokedex/internal/pokecache"
	"time"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	url := "https://pokeapi.co/api/v2/location-area/"

	cache := pokecache.NewCache(5 * time.Second)

	config := Config{
		Next:     &url,
		Previous: nil,
	}

	pokedex := map[string]Pokemon{}

	commands := map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Displays next location areas",
			callback:    commandMap,
		},
		"mapb": {
			name:        "map",
			description: "Displays previous location areas",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore",
			description: "Displays pokemon in the provided location",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Attempts to catch a pokemon by name",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Shows info of a cought pokemon by name",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "Shows acquired pokemon",
			callback:    commandPokedex,
		},
	}

	for {
		fmt.Print("Pokedex > ")
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				fmt.Fprintln(os.Stderr, "error:", err)
			}
			fmt.Println("")
			return
		}

		prompt := scanner.Text()
		sanitized := cleanInput(prompt)
		command := sanitized[0]

		arg := ""

		if len(sanitized) > 1 {
			arg = sanitized[1]
		}

		cmd, ok := commands[command]
		if !ok {
			fmt.Println("Unknown command")
			continue
		}

		err := cmd.callback(&config, pokedex, cache, arg)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
		}

	}
}
