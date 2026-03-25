package main

import (
	"bufio"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/psuedoforce/pokedex/internal/pokecache"
	"github.com/psuedoforce/pokedex/types"
)

var pokeStore map[string]types.Pokemon
var commandMap map[string]cliCommand

type URL string

const (
	LocationURL URL = "https://pokeapi.co/api/v2/location-area/"
	PokemonURL  URL = "https://pokeapi.co/api/v2/pokemon"
)

type config struct {
	Next URL
	Prev URL
}

type cliCommand struct {
	name     string
	desc     string
	callback func(c *config, args ...string) error
}

var pokeCache *pokecache.CacheMap

func main() {
	pokeStore = map[string]types.Pokemon{}
	pokeConfig := config{
		Next: LocationURL,
		Prev: URL(""),
	}

	interval := 60 * time.Second
	pokeCache = pokecache.NewCache(interval)
	commandMap = map[string]cliCommand{
		"exit": {
			name:     "exit",
			desc:     "Exit the Pokedex",
			callback: commandExit,
		},
		"help": {
			name:     "help",
			desc:     "Usage of Pokedex",
			callback: commandHelp,
		},
		"map": {
			name:     "map",
			desc:     "Fetch next location areas",
			callback: commandMapF,
		},
		"mapb": {
			name:     "mapb",
			desc:     "Fetch prev location areas",
			callback: commandMapB,
		},
		"explore": {
			name:     "explore",
			desc:     "List of pokemons available in the area",
			callback: commandExplore,
		},
		"catch": {
			name:     "catch",
			desc:     "Catches the pokemon",
			callback: commandCatch,
		},
		"inspect": {
			name:     "inspect",
			desc:     "Inspect caught pokemon",
			callback: commandInspect,
		},
		"pokedex": {
			name:     "pokedex",
			desc:     "See the list of caught pokemons",
			callback: commandPokedex,
		},
	}
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("Pokedex > Type \"help\" to see list of available commands")
	for {
		fmt.Print("Pokedex > ")
		if scanner.Scan() {
			text := scanner.Text()
			parts := strings.Fields(text)
			if cmd, ok := commandMap[parts[0]]; ok {
				err := cmd.callback(&pokeConfig, parts[1:]...)
				if err != nil {
					fmt.Println(err)
				}
			} else {
				fmt.Println("Unknown command")
			}
		}
	}
}

func commandExit(c *config, args ...string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(c *config, args ...string) error {
	header := "Welcome to the Pokedex! \nUsage: \n"
	commands := ""
	keys := []string{}
	for k, _ := range commandMap {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		v := commandMap[k]
		commands += fmt.Sprintf("%s : %s\n", v.name, v.desc)
	}
	finalHelp := header + commands
	fmt.Println(finalHelp)
	return nil
}

func commandMapF(pokeConfig *config, args ...string) error {
	var result types.LocationAreas
	res, err := callApi(pokeConfig.Next, &result)
	if err != nil {
		return err
	}
	if res.Previous != nil {
		pokeConfig.Prev = URL(*res.Previous)
	}
	pokeConfig.Next = URL(res.Next)
	for _, r := range res.Results {
		fmt.Println(r.Name)
	}
	return nil
}

func commandMapB(pokeConfig *config, args ...string) error {
	if pokeConfig.Prev == "" {
		fmt.Println("you're on the first page")
		return nil
	}
	var result types.LocationAreas
	res, err := callApi(pokeConfig.Prev, result)
	if err != nil {
		return err
	}
	if res.Previous != nil {
		pokeConfig.Prev = URL(*res.Previous)
	}
	pokeConfig.Next = URL(res.Next)
	for _, r := range res.Results {
		fmt.Println(r.Name)
	}
	return nil
}

func commandExplore(c *config, args ...string) error {
	location := args[0]
	url := LocationURL + "/" + URL(location)
	var result types.LocationPokemon
	res, err := callApi(url, &result)
	if err != nil {
		return err
	}
	for _, item := range res.PokemonEncounters {
		fmt.Println(item.Pokemon.Name)
	}
	return nil
}

func commandCatch(c *config, args ...string) error {
	var result types.Pokemon
	pokemon := args[0]
	if _, ok := pokeStore[pokemon]; ok {
		fmt.Printf("%s already caught \n", pokemon)
		return nil
	}

	url := PokemonURL + "/" + URL(pokemon)
	fmt.Printf("Throwing a Pokeball at %s... \n", pokemon)
	res, err := callApi(url, &result)
	if err != nil {
		return err
	}
	userExp, _ := rand.Int(rand.Reader, big.NewInt(200))
	baseExp := res.BaseExperience

	if (*userExp).Cmp(big.NewInt(int64(baseExp))) == -1 {
		fmt.Printf("%s escaped \n", pokemon)
		fmt.Printf("Your experience level: %v \n", (*userExp).Int64())
		fmt.Printf("Required expeirence level: %v \n", baseExp)
	} else {
		pokeStore[pokemon] = *res
		fmt.Printf("%s was caught! \n", pokemon)
	}
	return nil
}

func commandInspect(c *config, args ...string) error {
	pokemon := args[0]
	res, ok := pokeStore[pokemon]
	if !ok {
		return errors.New("you have not caught that pokemon")
	}
	prettyR, err := json.MarshalIndent(res, "", "    ")
	if err != nil {
		fmt.Println("Error decoding pokemon")
		return err
	}
	fmt.Println(string(prettyR))
	return nil
}

func commandPokedex(c *config, args ...string) error {
	pokeList := ""
	for _, v := range pokeStore {
		pokeList += fmt.Sprintf("- %s\n", v.Name)
	}
	if pokeList != "" {
		fmt.Println("Your Pokedex:")
		fmt.Println(pokeList)
	}
	return nil
}

func callApi[T types.ResponseTypes](url URL, result T) (T, error) {
	var pokeResponse []byte
	cache, ok := (*pokeCache).Get(string(url))
	if ok {
		// fmt.Printf("GOT RESPONSE FROM CACHE  - %s \n", url)
		pokeResponse = cache
	} else {
		req, err := http.NewRequest("GET", string(url), nil)
		if err != nil {
			return result, errors.New("Unable to create request")
		}
		client := &http.Client{}
		resp, err := client.Do(req)
		if err != nil {
			return result, errors.New("Network Error")
		}
		pokeResponse, err = io.ReadAll(resp.Body)
		if err != nil {
			return result, err
		}
		// fmt.Printf("GOT RESPONSE FROM API  - %s \n", url)
		(*pokeCache).Add(string(url), pokeResponse)
		// fmt.Printf("ADDING TO CACHE with KEY - %s \n", url)
		// fmt.Printf("API CALL RESPONSE: %v", string(pokeResponse))
		defer resp.Body.Close()
	}
	// decoder := json.NewDecoder(pokeResponse)
	// e := decoder.Decode(&result)
	e := json.Unmarshal(pokeResponse, &result)
	if e != nil {
		return result, fmt.Errorf("Unable to parse error %w", e)
	}
	return result, nil
}

func ptrString(s string) *string {
	return &s
}
