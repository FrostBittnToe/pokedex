package main

import "fmt"

func commandPokedex(c *config, args []string) error {
	fmt.Println("Your Pokedex:")
	for pokemon := range c.Player.catchedPokemons {
		fmt.Printf("  - %s\n", pokemon)
	}
	return nil
}