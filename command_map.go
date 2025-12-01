package main

import (
	"fmt"
)

func commandMapNext(c *config, args []string) error {
	return commandMap(c, c.NextURL)
}

func commandMapPrevious(c *config, args []string) error {
	return commandMap(c, c.PreviousURL)
}

func commandMap(c *config, url *string) error {
	areaLocations, err := c.Client.GetLocationAreas(url)
	if err != nil {
		return err
	}

	c.NextURL = areaLocations.Next
	c.PreviousURL = areaLocations.Previous

	for _, location := range areaLocations.Results {
		fmt.Println(location.Name)
	}

	return nil
}