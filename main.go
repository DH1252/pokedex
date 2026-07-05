package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"pokedexcli/internal/pokecache"
	"sort"
	"strings"
	"time"

	"github.com/nao1215/prompt"
)

type cliCommand struct {
	name        string
	description string
	callback    func(args []string) error
	parameters  []string
}
type config struct {
	prevURL *string
	nextURL *string
}
type Pokemon struct {
	Name string `json:"name"`
	URL  string `json:"url"`
	data map[string]any
}

type pokemon_data struct {
	Name   string
	Height int
	Weight int
	Stats  []map[string]any
	Types  []map[string]any
}

var commands map[string]cliCommand
var cfg config
var Cache *pokecache.Cache
var userPokemon map[string]Pokemon

func init() {
	Cache = pokecache.NewCache(5 * 60 * time.Second)
	// initialize commands in init to avoid an initialization cycle
	userPokemon = make(map[string]Pokemon)
	commands = map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex REPL",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Display help information",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Display the map of the Pokedex",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Display the previous map of the Pokedex",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore",
			description: "Explore a specific location in the Pokedex",
			callback:    commandExplore,
			parameters:  []string{"location"},
		},
		"catch": {
			name:        "catch",
			description: "Catch a specific Pokemon in the Pokedex",
			callback:    commandCatch,
			parameters:  []string{"pokemon"},
		},
		"inspect": {
			name:        "inspect",
			description: "Inspect a specific Pokemon in the Pokedex",
			callback:    commandInspect,
			parameters:  []string{"pokemon"},
		},
		"pokedex": {
			name:        "pokedex",
			description: "Display the list of caught Pokemon in the Pokedex",
			callback:    commandPokedex,
		},
	}
}

func commandExit(args []string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}
func commandHelp(args []string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Print("\n")
	for _, cmd := range commands {
		fmt.Printf("  %s - %s\n", cmd.name, cmd.description)
	}
	return nil
}

func commandPokedex(args []string) error {
	if len(userPokemon) == 0 {
		fmt.Println("You haven't caught any Pokemon yet!")
		return nil
	}
	fmt.Println("Your caught Pokemon:")
	for name := range userPokemon {
		fmt.Println(name)
	}
	return nil
}

func commandExplore(args []string) error {
	location := args[0]
	var jsonres map[string]any
	url := fmt.Sprintf("https://pokeapi.co/api/v2/location-area/%s", location)
	if cachedData, exists := Cache.Get(url); exists {
		if err := json.Unmarshal(cachedData, &jsonres); err != nil {
			return fmt.Errorf("failed to parse cached explore data: %v", err)
		}
	} else {
		resp, err := http.Get(url)
		if err != nil {
			return fmt.Errorf("failed to fetch explore data: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("failed to fetch explore data: received status code %d", resp.StatusCode)
		}

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return fmt.Errorf("failed to read explore data: %v", err)
		}
		if err := json.Unmarshal(body, &jsonres); err != nil {
			return fmt.Errorf("failed to parse explore data: %v", err)
		}
		Cache.Add(url, body)
	}
	if pokemonEncounters, exists := jsonres["pokemon_encounters"]; exists {
		if encountersArray, ok := pokemonEncounters.([]any); ok {
			for _, encounter := range encountersArray {
				if encounterMap, ok := encounter.(map[string]any); ok {
					if pokemon, exists := encounterMap["pokemon"]; exists {
						if pokemonMap, ok := pokemon.(map[string]any); ok {
							if name, exists := pokemonMap["name"]; exists {
								fmt.Println(name)
							}
						}
					}
				}
			}
		}
	}
	return nil
}

func commandInspect(args []string) error {
	pokemon := args[0]
	if p, exists := userPokemon[pokemon]; exists {
		fmt.Printf("Inspecting %s...\n", p.Name)
		pokemonData := p.data
		if name, ok := pokemonData["name"].(string); ok {
			fmt.Printf("Name: %s\n", name)
		}
		if height, ok := pokemonData["height"].(float64); ok {
			fmt.Printf("Height: %.1f\n", height)
		}
		if weight, ok := pokemonData["weight"].(float64); ok {
			fmt.Printf("Weight: %.1f\n", weight)
		}
		if stats, ok := pokemonData["stats"].([]any); ok {
			fmt.Println("Stats:")
			for _, stat := range stats {
				if statMap, ok := stat.(map[string]any); ok {
					if statName, exists := statMap["stat"]; exists {
						if statNameMap, ok := statName.(map[string]any); ok {
							if name, exists := statNameMap["name"]; exists {
								if baseStat, exists := statMap["base_stat"]; exists {
									fmt.Printf("  %s: %.1f\n", name, baseStat)
								}
							}
						}
					}
				}
			}
		}
		if types, ok := pokemonData["types"].([]any); ok {
			fmt.Println("Types:")
			for _, t := range types {
				if typeMap, ok := t.(map[string]any); ok {
					if typeInfo, exists := typeMap["type"]; exists {
						if typeInfoMap, ok := typeInfo.(map[string]any); ok {
							if name, exists := typeInfoMap["name"]; exists {
								fmt.Printf("  %s\n", name)
							}
						}
					}
				}
			}
		}
	} else {
		fmt.Printf("You haven't caught %s yet!\n", pokemon)
	}
	return nil
}

func commandCatch(args []string) error {
	pokemon := args[0]
	if _, exists := userPokemon[pokemon]; exists {
		fmt.Printf("You already caught %s!\n", pokemon)
		return nil
	}
	var jsonres map[string]any
	url := fmt.Sprintf("https://pokeapi.co/api/v2/pokemon/%s", pokemon)
	if cachedData, exists := Cache.Get(url); exists {
		if err := json.Unmarshal(cachedData, &jsonres); err != nil {
			return fmt.Errorf("failed to parse cached catch data: %v", err)
		}
	} else {
		resp, err := http.Get(url)
		if err != nil {
			return fmt.Errorf("failed to fetch catch data: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode == 404 {
			return fmt.Errorf("Pokemon '%s' not found", pokemon)
		}
		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("failed to fetch catch data: received status code %d", resp.StatusCode)
		}

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return fmt.Errorf("failed to read catch data: %v", err)
		}
		if err := json.Unmarshal(body, &jsonres); err != nil {
			return fmt.Errorf("failed to parse catch data: %v", err)
		}
		Cache.Add(url, body)
	}
	if name, exists := jsonres["name"]; exists {
		const catchTarget = 25.0
		baseExp, ok := jsonres["base_experience"].(float64)
		if !ok {
			return fmt.Errorf("failed to retrieve base_experience for Pokemon '%s'", name)
		}
		catchProb := catchTarget / baseExp
		if catchProb > 1.0 {
			catchProb = 1.0
		}
		if catchProb < 0.05 {
			catchProb = 0.05
		}
		nameStr, ok := name.(string)
		if !ok {
			return fmt.Errorf("failed to retrieve name for Pokemon '%s'", name)
		}
		fmt.Printf("Throwing a Pokeball at %s...", nameStr)
		if rand.Float64() < catchProb {
			userPokemon[nameStr] = Pokemon{Name: nameStr, URL: url, data: jsonres}
			fmt.Printf("\nYou caught %s!\n", nameStr)
		} else {
			fmt.Printf("\n%s escaped!\n", nameStr)
		}
	}
	return nil
}

func commandMap(args []string) error {
	var url string
	var jsonres map[string]any
	if cfg.nextURL != nil {
		url = *cfg.nextURL
	} else {
		url = "https://pokeapi.co/api/v2/location-area"
	}
	if cachedData, exists := Cache.Get(url); exists {
		if err := json.Unmarshal(cachedData, &jsonres); err != nil {
			return fmt.Errorf("failed to parse cached map data: %v", err)
		}
	} else {
		resp, err := http.Get(url)
		if err != nil {
			return fmt.Errorf("failed to fetch map data: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("failed to fetch map data: received status code %d", resp.StatusCode)
		}

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return fmt.Errorf("failed to read map data: %v", err)
		}
		if err := json.Unmarshal(body, &jsonres); err != nil {
			return fmt.Errorf("failed to parse map data: %v", err)
		}
		Cache.Add(url, body)
	}
	cfg.prevURL = nil
	if prev, ok := jsonres["previous"].(string); ok {
		cfg.prevURL = &prev
	}
	cfg.nextURL = nil
	if next, ok := jsonres["next"].(string); ok {
		cfg.nextURL = &next
	}
	if results, exists := jsonres["results"]; exists {
		if resultsArray, ok := results.([]any); ok {
			for _, result := range resultsArray {
				if resultMap, ok := result.(map[string]any); ok {
					if name, exists := resultMap["name"]; exists {
						fmt.Println(name)
					}
				}
			}
		}
	}
	return nil
}

func commandMapb(args []string) error {
	var jsonres map[string]any
	if cfg.prevURL == nil {
		fmt.Println("you're on the first page")
		return nil
	}
	if cachedData, exists := Cache.Get(*cfg.prevURL); exists {
		if err := json.Unmarshal(cachedData, &jsonres); err != nil {
			return fmt.Errorf("failed to parse cached previous map data: %v", err)
		}
	} else {
		resp, err := http.Get(*cfg.prevURL)
		if err != nil {
			return fmt.Errorf("failed to fetch previous map data: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("failed to fetch previous map data: received status code %d", resp.StatusCode)
		}
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return fmt.Errorf("failed to read previous map data: %v", err)
		}
		if err := json.Unmarshal(body, &jsonres); err != nil {
			return fmt.Errorf("failed to parse previous map data: %v", err)
		}
		Cache.Add(*cfg.prevURL, body)
	}
	cfg.nextURL = nil
	if next, ok := jsonres["next"].(string); ok {
		cfg.nextURL = &next
	}
	cfg.prevURL = nil
	if prev, ok := jsonres["previous"].(string); ok {
		cfg.prevURL = &prev
	}
	if results, exists := jsonres["results"]; exists {
		if resultsArray, ok := results.([]any); ok {
			for _, result := range resultsArray {
				if resultMap, ok := result.(map[string]any); ok {
					if name, exists := resultMap["name"]; exists {
						fmt.Println(name)
					}
				}
			}
		}
	}
	return nil
}

func main() {
	completer := func(d prompt.Document) []prompt.Suggestion {
		var out []prompt.Suggestion
		input := strings.ToLower(d.GetWordBeforeCursor())
		for name, cmd := range commands {
			if strings.HasPrefix(name, input) {
				out = append(out, prompt.Suggestion{
					Text:        name,
					Description: cmd.description,
				})
			}
		}
		sort.Slice(out, func(i, j int) bool { return out[i].Text < out[j].Text })
		return out
	}

	p, err := prompt.New("Pokedex > ",
		prompt.WithCompleter(completer),
		prompt.WithMemoryHistory(500),
	)
	if err != nil {
		fmt.Printf("Error initializing prompt: %v\n", err)
		os.Exit(1)
	}
	defer p.Close()

	for {
		line, err := p.Run()
		if err != nil {
			switch {
			case errors.Is(err, prompt.ErrEOF):
				fmt.Println()
				return
			case errors.Is(err, prompt.ErrInterrupted):
				continue
			default:
				fmt.Fprintln(os.Stderr, err)
				return
			}
		}
		input := cleanInput(line)
		if len(input) == 0 {
			continue
		}
		if cmd, exists := commands[input[0]]; exists {
			params := input[1:]
			if len(params) < len(cmd.parameters) {
				fmt.Printf("Usage: %s %s\n", cmd.name, strings.Join(cmd.parameters, " "))
				continue
			}
			if err := cmd.callback(params); err != nil {
				fmt.Fprintf(os.Stderr, "Error executing command '%s': %v\n", cmd.name, err)
			}
		} else {
			fmt.Printf("Unknown command: %s \n", input[0])
		}
	}
}
