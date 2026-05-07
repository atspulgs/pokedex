package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/atspulgs/pokedexcli/internal/pokeapi"
	"github.com/atspulgs/pokedexcli/internal/pokecache"
)

type cliCommand struct {
	name        string
	description string
	callback    func(args ...string) error
}

var supportedCommands map[string]cliCommand
var next string = "https://pokeapi.co/api/v2/location-area?offset=0&limit=20"
var previous string
var cache = pokecache.NewCache(5 * time.Second)
var pokedex map[string]pokeapi.Pokemon = make(map[string]pokeapi.Pokemon)

func main() {
	supportedCommands = map[string]cliCommand{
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
			description: "Show the next 20 locations",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Show the previous 20 locations",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore",
			description: "List pokemon encounters of the specified location",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Attemots to catch a pokemon",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Inspect details of a pokemon you've caught before",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "List all caught pokemon",
			callback:    commandPokedex,
		},
	}
	scanner := bufio.NewScanner(os.Stdin)
	var cleanedInput []string
	var command string
	var parameters []string
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		cleanedInput = cleanInput(scanner.Text())
		command = cleanedInput[0]
		parameters = cleanedInput[1:]
		if cmd, ok := supportedCommands[command]; ok {
			err := cmd.callback(parameters...)
			if err != nil {
				fmt.Println(err)
			}
			continue
		} else {
			fmt.Println("Unknown command")
			continue
		}
	}
}

func cleanInput(text string) []string {
	return strings.Fields(strings.ToLower(text))
}

func commandExit(args ...string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(args ...string) error {
	usage := "Welcome to the Pokedex!\nUsage:\n\n"
	for _, cliCommand := range supportedCommands {
		usage += fmt.Sprintf("%s: %s\n", cliCommand.name, cliCommand.description)
	}
	fmt.Print(usage)
	return nil
}

func makeLocationAreaCall(url string) ([]pokeapi.RespShallowLocationsResult, error) {
	var data []byte
	if cached, found := cache.Get(url); found {
		data = cached
	} else {
		res, err := http.Get(url)
		if err != nil {
			fmt.Println("Failed to fetch the given URL")
			return nil, err
		}
		defer res.Body.Close()
		if res.StatusCode < 200 || res.StatusCode > 299 {
			fmt.Printf("Status code outside the success codes: %d\n", res.StatusCode)
			return nil, fmt.Errorf("bad status code: %d", res.StatusCode)
		}

		data, err = io.ReadAll(res.Body)
		if err != nil {
			fmt.Println("Failed to read the byes from response body")
			return nil, err
		}
		cache.Add(url, data)
	}

	var locationAreaResp pokeapi.RespShallowLocations
	if err := json.Unmarshal(data, &locationAreaResp); err != nil {
		fmt.Println("Failed to unmarshal the byte slice")
		return nil, err
	}

	next = locationAreaResp.Next
	previous = locationAreaResp.Previous

	return locationAreaResp.Results, nil
}

func commandMap(args ...string) error {
	if next == "" {
		fmt.Println("you're on the last page")
		return nil
	}
	locations, err := makeLocationAreaCall(next)
	if err != nil {
		fmt.Println("Failed to retrieve the next 20 areas")
	}
	for _, location := range locations {
		fmt.Println(location.Name)
	}
	return nil
}

func commandMapb(args ...string) error {
	if previous == "" {
		fmt.Println("you're on the first page")
		return nil
	}
	locations, err := makeLocationAreaCall(previous)
	if err != nil {
		fmt.Println("Failed to retrieve the previous 20 areas")
	}
	for _, location := range locations {
		fmt.Println(location.Name)
	}
	return nil
}

func commandExplore(args ...string) error {
	if len(args) < 1 {
		return fmt.Errorf("Location requirted.")
	}

	var url string = "https://pokeapi.co/api/v2/location-area/" + args[0]

	var data []byte
	if cached, found := cache.Get(url); found {
		data = cached
	} else {
		res, err := http.Get(url)
		if err != nil {
			fmt.Println("Failed to fetch the given URL")
			return err
		}
		defer res.Body.Close()
		if res.StatusCode < 200 || res.StatusCode > 299 {
			fmt.Printf("Status code outside the success codes: %d\n", res.StatusCode)
			return fmt.Errorf("bad status code: %d", res.StatusCode)
		}

		data, err = io.ReadAll(res.Body)
		if err != nil {
			fmt.Println("Failed to read the byes from response body")
			return err
		}
		cache.Add(url, data)
	}

	var parsed pokeapi.RespDeepLocation
	if err := json.Unmarshal(data, &parsed); err != nil {
		fmt.Println("Failed to unmarshal the byte slice")
		return err
	}

	fmt.Printf("Exploring %s...\nFound Pokemon:\n", parsed.Name)

	for _, encounter := range parsed.PokemonEncounters {
		fmt.Printf(" - %s\n", encounter.Pokemon.Name)
	}

	return nil
}

func commandCatch(args ...string) error {
	if len(args) < 1 {
		return fmt.Errorf("Pokemon name requirted.")
	}

	var url string = "https://pokeapi.co/api/v2/pokemon/" + args[0]
	var data []byte

	res, err := http.Get(url)
	if err != nil {
		fmt.Println("Failed to fetch the given URL")
		return err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode > 299 {
		fmt.Printf("Status code outside the success codes: %d\n", res.StatusCode)
		return fmt.Errorf("bad status code: %d", res.StatusCode)
	}

	data, err = io.ReadAll(res.Body)
	if err != nil {
		fmt.Println("Failed to read the byes from response body")
		return err
	}

	var pokemon pokeapi.Pokemon
	if err := json.Unmarshal(data, &pokemon); err != nil {
		fmt.Println("Failed to unmarshal the byte slice")
		return err
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", pokemon.Name)
	var chance int = pokemon.BaseExperience
	roll := rand.Intn(chance)
	var caught bool = roll%20 == 0

	if caught {
		pokedex[pokemon.Name] = pokemon
		fmt.Printf("%s was caught!\n", pokemon.Name)
		fmt.Println("You may now inspect it with the inspect command.")
	} else {
		fmt.Printf("%s escaped!\n", pokemon.Name)
	}

	return nil
}

func commandInspect(args ...string) error {
	if len(args) < 1 {
		return fmt.Errorf("Pokemon name requirted.")
	}

	if pokemon, found := pokedex[args[0]]; found {
		fmt.Printf("Name: %s\nHeight: %d\nWeight: %d\nStats:\n", pokemon.Name, pokemon.Height, pokemon.Weight)
		for _, stat := range pokemon.Stats {
			fmt.Printf("  -%s: %d\n", stat.Stat.Name, stat.BaseStat)
		}
		fmt.Println("Types: ")
		for _, t := range pokemon.Types {
			fmt.Printf("  -%s\n", t.Type.Name)
		}
	} else {
		return fmt.Errorf("you have not caught that pokemon")
	}

	return nil
}

func commandPokedex(args ...string) error {
	fmt.Println("Your Pokedex:")
	for key := range pokedex {
		fmt.Printf("  - %s\n", key)
	}
	return nil
}
