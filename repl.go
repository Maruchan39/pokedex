package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"pokedex/internal/pokeapi"
	"pokedex/internal/pokecache"
	"strings"
)

func commandExit(config *Config, pokedex map[string]Pokemon, cache *pokecache.Cache, param string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(config *Config, pokedex map[string]Pokemon, cache *pokecache.Cache, param string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()
	fmt.Println("help: Displays a help message")
	fmt.Println("exit: Exit the Pokedex")
	fmt.Println("map: Displays next location areas")
	fmt.Println("mapb: Displays previous location areas")
	return nil
}

func commandMap(config *Config, pokedex map[string]Pokemon, cache *pokecache.Cache, param string) error {
	if config.Next == nil {
		fmt.Printf("you're on the last page\n")
		return nil
	}

	var body []byte
	var err error

	val, cached := cache.Get(*config.Next)

	if cached {
		body = val
	} else {
		body, err = pokeapi.Get(*config.Next)
		if err != nil {
			return err
		}
		cache.Add(*config.Next, body)
	}

	data := PokemonLocationResponse{}
	err = json.Unmarshal(body, &data)
	if err != nil {
		return err
	}

	for _, loc := range data.Results {
		fmt.Printf("%s\n", loc.Name)
	}

	config.Next = data.Next
	config.Previous = data.Previous

	return nil
}

func commandMapb(config *Config, pokedex map[string]Pokemon, cache *pokecache.Cache, param string) error {

	if config.Previous == nil {
		fmt.Printf("you're on the first page\n")
		return nil
	}

	var body []byte
	var err error

	val, cached := cache.Get(*config.Previous)

	if cached {
		body = val
	} else {
		body, err = pokeapi.Get(*config.Previous)
		if err != nil {
			return err
		}
		cache.Add(*config.Previous, body)
	}

	data := PokemonLocationResponse{}
	err = json.Unmarshal(body, &data)
	if err != nil {
		return err
	}

	for _, loc := range data.Results {
		fmt.Printf("%s\n", loc.Name)
	}

	config.Next = data.Next
	config.Previous = data.Previous

	return nil
}

func commandExplore(config *Config, pokedex map[string]Pokemon, cache *pokecache.Cache, param string) error {
	if param == "" {
		fmt.Printf("please provide a location name\n")
		return nil
	}

	url := fmt.Sprintf("https://pokeapi.co/api/v2/location-area/%s", param)

	var body []byte
	var err error

	fmt.Printf("Exploring %s...\n", param)
	val, cached := cache.Get(url)

	if cached {
		body = val
	} else {
		body, err = pokeapi.Get(url)
		if err != nil {
			return err
		}
		cache.Add(url, body)
	}

	data := PokemonLocationByNameResponse{}
	err = json.Unmarshal(body, &data)
	if err != nil {
		return err
	}

	fmt.Println("Found Pokemon:")
	for _, pokemonEncounter := range data.Pokemon_Encounters {
		fmt.Printf("- %s\n", pokemonEncounter.Pokemon.Name)
	}

	return nil
}

func commandCatch(config *Config, pokedex map[string]Pokemon, cache *pokecache.Cache, param string) error {
	if param == "" {
		fmt.Printf("please provide a pokemon name\n")
		return nil
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", param)

	url := fmt.Sprintf("https://pokeapi.co/api/v2/pokemon/%s", param)

	var body []byte
	var err error

	val, cached := cache.Get(url)

	if cached {
		body = val
	} else {
		body, err = pokeapi.Get(url)
		if err != nil {
			return err
		}
		cache.Add(url, body)
	}

	data := Pokemon{}
	err = json.Unmarshal(body, &data)
	if err != nil {
		return err
	}

	pokemonExperience := data.Base_experience

	bonus := pokemonExperience / 2

	bonus = min(bonus, 50)

	throw := rand.Intn(pokemonExperience) + bonus

	if throw > pokemonExperience {
		fmt.Printf("%s was caught!\n", param)
		pokedex[data.Name] = data
	} else {
		fmt.Printf("%s escaped!\n", param)
	}

	return nil
}

func commandInspect(config *Config, pokedex map[string]Pokemon, cache *pokecache.Cache, param string) error {
	if param == "" {
		fmt.Println("please provide a pokemon name")
		return nil
	}

	pokemon, exists := pokedex[param]
	if !exists {
		fmt.Printf("%s has not been caught yet\n", param)
		return nil
	}

	fmt.Printf("Name: %s\n", pokemon.Name)
	fmt.Printf("Height: %d\n", pokemon.Height)
	fmt.Printf("Weight: %d\n", pokemon.Weight)
	fmt.Println("Stats:")
	for _, s := range pokemon.Stats {
		fmt.Printf("  -%s: %d\n", s.Stat.Name, s.Base_stat)
	}
	fmt.Println("Types:")
	for _, t := range pokemon.Types {
		fmt.Printf("  - %s\n", t.Type.Name)
	}

	return nil
}

func commandPokedex(config *Config, pokedex map[string]Pokemon, cache *pokecache.Cache, param string) error {
	if len(pokedex) == 0 {
		fmt.Println("you have no pokemon")
		return nil
	}

	fmt.Println("Your Pokedex:")
	for _, p := range pokedex {
		fmt.Printf("- %s\n", p.Name)
	}

	return nil
}

func cleanInput(text string) []string {
	words := strings.Fields(text)
	for word := range words {
		words[word] = strings.ToLower(words[word])
	}
	return words
}
