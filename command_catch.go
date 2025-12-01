package main

import (
	"fmt"
	"math"
	"math/rand"
)

func catchProbability(baseExperience float64) float64 {
	a := 1.4
	b := 0.011885

	prob := a * math.Exp(-b*baseExperience)

	return prob
}

func commandCatch(c *config, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("please provide a pokemon name")
	}
	pokemonName := args[0]

	pokemonDetails, err := c.Client.GetPokemonDetails(pokemonName)
	if err != nil {
		return err
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", pokemonName)

	baseExperience := pokemonDetails.BaseExperience
	catchProbability := catchProbability(float64(baseExperience))

	if catchProbability > rand.Float64() {
		fmt.Printf("%s was caught!\n", pokemonName)
		c.Player.catchedPokemons[pokemonName] = pokemonDetails
		fmt.Printf("You may now inspect it with the inspect command.\n")
	} else {
		fmt.Printf("%s escaped!\n", pokemonName)
	}
	return nil
}