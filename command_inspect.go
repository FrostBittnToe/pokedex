package main

import "fmt"

func commandInspect(cfg *config, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("please provide a pokemon name")
	}
	pokemonName := args[0]

	pokemonDetails, ok := cfg.Player.catchedPokemons[pokemonName]
	if !ok {
		return fmt.Errorf("pokemon not caught %s", pokemonName)
	}

	fmt.Printf("Name: %s\n", pokemonDetails.Name)
	fmt.Printf("Height: %d\n", pokemonDetails.Height)
	fmt.Printf("Weight: %d\n", pokemonDetails.Weight)

	fmt.Println("Stats:")
	for _, stat := range pokemonDetails.Stats {
		fmt.Printf("  -%s: %d\n", stat.Stat.Name, stat.BaseStat)
	}

	fmt.Println("Types:")
	for _, t := range pokemonDetails.Types {
		fmt.Printf("   -%s\n", t.Type.Name)
	}

	return nil
}