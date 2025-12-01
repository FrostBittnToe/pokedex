package main

import (
	"fmt"
)

func commandExplore(c *config, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("please provide a location to explore")
	}
	location := args[0]

	locationDetails, err := c.Client.GetLocationDetails(&location)
	if err != nil {
		return err
	}

	fmt.Printf("Exploring location %s...\n", location)
	fmt.Println("Found Pokemon:")
	for _, p := range locationDetails.PokemonEncounters {
		fmt.Printf(" - %+v\n", p.Pokemon.Name)
	}
	return nil
}