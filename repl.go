package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/FrostBittnToe/pokedexcli/pokeapi"
)

type config struct {
	NextURL 	*string
	PreviousURL *string
	Client		pokeapi.Client
	Player 		Player
}

type Player struct {
	catchedPokemons map[string]*pokeapi.PokemonDetails
}

type cliCommand struct {
	name		string
	description string
	callback	func(*config, []string) error
}

func getcliCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:		 "exit",
			description: "Exit the Pokedex",
			callback:	 commandExit,
		},
		"help": {
			name:		 "help",
			description: "Help menu",
			callback:	 commandHelp,
		},
		"map": {
			name: 		 "map",
			description: "Display next locations",
			callback: 	 commandMapNext,
		},
		"mapb": {
			name: 		 "mapb",
			description: "Display previous locations",
			callback: 	 commandMapPrevious,
		},
		"explore": {
			name:		 "explore",
			description: "Display a list of pokemons in given location",
			callback: 	 commandExplore,
		},
		"catch": {
			name: 		 "catch",
			description: "Try to catch a given pokemon",
			callback: 	 commandCatch,
		},
		"inspect": {
			name: 		 "inspect",
			description: "Inspect a pokemon",
			callback:	 commandInspect,
		},
		"pokedex": {
			name: 		 "pokedex",
			description: "Print catched pokemons",
			callback: 	 commandPokedex,
		},
	}
}

func cleanInput(text string) []string {
	text_lower := strings.ToLower(text)
	words := strings.Fields(text_lower)
	return words
}

func repl() {

	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("Pokedex > ")
	c := &config{
		Client: *pokeapi.NewClient(10 * time.Second),
		Player: Player{
			catchedPokemons: make(map[string]*pokeapi.PokemonDetails),
		},
	}
	commands := getcliCommands()
	

	
	for {
		scanner.Scan()
		cleanedInput := cleanInput(scanner.Text())
		if len(cleanedInput) == 0 {
			continue
		}

		commandName := cleanedInput[0]
		commandArgs := cleanedInput[1:]

		command, ok := commands[commandName]
		if ok {
			err := command.callback(c, commandArgs)
			if err != nil {
				fmt.Println(err)
			}
		} else {
			fmt.Println("Unknown command")
		}
		fmt.Print("Pokedex > ")
	}
}