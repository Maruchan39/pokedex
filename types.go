package main

import (
	"pokedex/internal/pokecache"
)

type Config struct {
	Next     *string
	Previous *string
}

type cliCommand struct {
	name        string
	description string
	callback    func(config *Config, pokedex map[string]Pokemon, cache *pokecache.Cache, param string) error
}

type PokemonLocationResponse struct {
	Count    int
	Next     *string
	Previous *string
	Results  []Location
}

type Location struct {
	Name string
	URL  string
}

type PokemonLocationByNameResponse struct {
	Pokemon_Encounters []PokemonEncounter
}

type PokemonEncounter struct {
	Pokemon Pokemon
}

type StatInfo struct {
	Name string
	URL  string
}

type PokemonStat struct {
	Base_stat int
	Effort    int
	Stat      StatInfo
}

type TypeInfo struct {
	Name string
	URL  string
}

type PokemonType struct {
	Slot int
	Type TypeInfo
}

type Pokemon struct {
	Name            string
	URL             string
	ID              int
	Base_experience int
	Height          int
	Weight          int
	Stats           []PokemonStat
	Types           []PokemonType
}
