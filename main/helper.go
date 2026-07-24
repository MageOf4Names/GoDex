package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"strings"

	"github.com/MageOf4Names/GoDex/internal"
)

// Struct to contain pokemon species data
type Pokemon struct {
	Name   string `json:"name"`
	Exp    int    `json:"base_experience"`
	Height int    `json:"height"`
	Weight int    `json:"weight"`
	Stats  []struct {
		Base int `json:"base_stat"`
		Stat struct {
			Name string `json:"name"`
		} `json:"stat"`
	} `json:"stats"`
	Types []struct {
		Type struct {
			Name string `json:"name"`
		} `json:"type"`
	} `json:"types"`
}

// Struct to contain information about a location
type Location struct {
	AreaName   string `json:"name"`
	Encounters []struct {
		Pokemon struct {
			Name string `json:"name"`
			Url  string `json:"url"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

// Struct to contain information about the current state of the application
type config struct {
	index int
	url   string
	cache internal.Cache
	dex   map[string]Pokemon
}

// Struct for usable commands in REPL loop
type cliCommand struct {
	name        string
	description string
	callback    func(*config, ...string) error
}

// Creates a list of usable commands and returns them
func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"catch": {
			name:        "catch",
			description: "Attempts to catch a specified pokemon",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Inspects a caught pokemon",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "Lists all pokemon currently in the user's pokedex",
			callback:    commandDex,
		},
		"explore": {
			name:        "explore",
			description: "Lists all pokemon found in a specific area",
			callback:    commandExplore,
		},
		"map": {
			name:        "map",
			description: "Prints a list of 20 locations",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Prints a list of the previous 20 locations",
			callback:    commandMapb,
		},
		"exit": {
			name:        "exit",
			description: "Exit the pokedex",
			callback:    commandExit,
		},
	}
}

// Cleans the input collected from the REPL loop
// Breaks input into words, strips whitespace, and shifts to lowercase
func cleanInput(text string) []string {
	return strings.Fields(strings.ToLower(text))
}

// Command to close the pokedex
// Prints a goodbye message then immediately exits.
func commandExit(conf *config, args ...string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

// Command to bring up the help menu
// Prints a help menu message with useful commands then returns
func commandHelp(conf *config, args ...string) error {
	fmt.Println("\nWelcome to the Pokedex!")
	fmt.Print("Usage:\n\n")
	for _, cmd := range getCommands() {
		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
	}
	fmt.Println()
	return nil
}

// Retrieves a specific resource from a given URL from the pokeapi interface
// Returns the resource as a byte slice so it can be unmarshaled later
func getResource(url string) ([]byte, error) {
	// Create the get request and handle errors
	res, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	// Close the request at end of function
	defer res.Body.Close()

	// Read the input into a byte string and handle necessary errors
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	return body, nil
}

// Lists the next 20 locations from a list of locations on pokeapi
// Uses the config to get the current index and creates a loop of the next 20 entries
func commandMap(conf *config, args ...string) error {
	// Define response and error variables for later
	var res []byte
	var err error
	// Loop for 20 locations
	for i := 0; i < 20; i++ {
		url := fmt.Sprintf("%slocation-area/%d", conf.url, conf.index)

		// Check if the value has been cached
		val, exist := conf.cache.Get(url)
		// If so, use the cached value, otherwise make get request
		if exist {
			res = val
		} else {
			// Get the appropriate resource according to the config
			res, err = getResource(url)
			if err != nil {
				return err
			}
			// Add new resource to the cache
			conf.cache.Add(url, res)
		}
		// Unmarshal the data and print the result before iterating the config index
		location := Location{}
		err := json.Unmarshal(res, &location)
		if err != nil {
			return err
		}
		fmt.Println(location.AreaName)
		conf.index += 1
	}
	return nil
}

// Lists the previous 20 locations from a list of locations on pokeapi
// Uses the config to get the current index and creates a loop of the next 20 entries
func commandMapb(conf *config, args ...string) error {
	// Reduce the conf index by an appropriate amount
	if conf.index > 40 {
		conf.index -= 40
	} else if conf.index > 20 {
		conf.index -= 20
	}

	// Same logic as the map function from here, so just call that
	return commandMap(conf)
}

// Creates a list of all the pokemon found in a specific area
// Takes in the name of a location and prints the found pokemon of that location
func commandExplore(conf *config, args ...string) error {
	// Define response and error variables for later
	var res []byte
	var err error

	if len(args) != 1 {
		return errors.New("you must provide a location name")
	}
	url := conf.url + "location-area/" + args[0]

	// Check if the value has been cached
	val, exist := conf.cache.Get(url)
	// If so, use the cached value, otherwise make get request
	if exist {
		res = val
	} else {
		// Get the appropriate resource according to the config
		res, err = getResource(url)
		if err != nil {
			return err
		}
		// Add new resource to the cache
		conf.cache.Add(url, res)
	}

	// Unmarshal the data and print the result before iterating the config index
	location := Location{}
	err = json.Unmarshal(res, &location)
	if err != nil {
		return err
	}
	for _, val := range location.Encounters {
		fmt.Println(val.Pokemon.Name)
	}
	return nil
}

// Attempts to catch a pokemon with a corresponding name
// Takes the name of a pokemon, retreives the data, and randomly determines if it was caught or not
func commandCatch(conf *config, args ...string) error {
	// Define response and error variables for later
	var res []byte
	var err error

	if len(args) != 1 {
		return errors.New("you must provide a pokemon name")
	}
	url := conf.url + "pokemon/" + args[0]

	// Check if the value has been cached
	val, exist := conf.cache.Get(url)
	// If so, use the cached value, otherwise make get request
	if exist {
		res = val
	} else {
		// Get the appropriate resource according to the config
		res, err = getResource(url)
		if err != nil {
			return err
		}
		// Add new resource to the cache
		conf.cache.Add(url, res)
	}

	// Unmarshal the data and print the result before iterating the config index
	pok := Pokemon{}
	err = json.Unmarshal(res, &pok)
	if err != nil {
		return err
	}
	fmt.Printf("Throwing a Pokeball at %s...\n", args[0])
	if rand.Intn((pok.Exp/20)+1) == 1 {
		fmt.Printf("%s was caught!\n", args[0])
		conf.dex[args[0]] = pok
	} else {
		fmt.Printf("%s escaped!\n", args[0])
	}
	return nil
}

// Inspects a specified pokemon in the user's pokedex
func commandInspect(conf *config, args ...string) error {
	if len(args) != 1 {
		return errors.New("you must provide a pokemon name")
	}

	pok, exist := conf.dex[args[0]]
	if !exist {
		return errors.New("You have not caught a " + args[0] + " yet.")
	}
	fmt.Printf(`Name: %s

Height: %d decimeters
Weight: %d hectograms
Stats:
	-hp:      %d   -spd:     %d
	-atk:     %d   -def:     %d
	-sp. atk: %d   -sp. def: %d
Types:
	- %s
`, pok.Name, pok.Height, pok.Weight, pok.Stats[0].Base, pok.Stats[5].Base, pok.Stats[1].Base, pok.Stats[2].Base,
		pok.Stats[3].Base, pok.Stats[4].Base, pok.Types[0].Type.Name)
	if len(pok.Types) > 1 {
		fmt.Printf("	- %s\n", pok.Types[1].Type.Name)
	}
	return nil
}

// Lists all pokemon the user has caught.
func commandDex(conf *config, args ...string) error {
	if len(conf.dex) == 0 {
		return errors.New("Your pokedex is currently empty. Try catching some pokemon.")
	}

	fmt.Println("Your Pokedex:")
	for key := range conf.dex {
		fmt.Printf("  - %s\n", key)
	}
	return nil
}
