package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

type Location struct {
	Count    int       `json:"count"`
	Next     string    `json:"next"`
	Previous string    `json:"previous"`
	Results  []Results `json:"results"`
}

type Results struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

func commandMap(cfg *config) error {
	url := cfg.mapURLF

	loc, err := LocationReader(url)
	if err != nil {
		return errors.New("no locations after this")
	}

	cfg.mapURLF = loc.Next
	cfg.mapURLB = loc.Previous

	fmt.Println("Printing the next 20 locations...", url)
	LocationPrinter(&loc)

	return nil
}

func commandMapB(cfg *config) error {
	url := cfg.mapURLB
	loc, err := LocationReader(url)
	if err != nil {
		return errors.New("no locations before this")
	}

	cfg.mapURLF = loc.Next
	cfg.mapURLB = loc.Previous

	fmt.Println("\nPrinting the last 20 locations...", url)
	LocationPrinter(&loc)

	return nil
}

func LocationReader(url string) (Location, error) {
	res, err := http.Get(url)
	loc := Location{}
	if err != nil {
		return Location{}, err
	}
	txt, _ := io.ReadAll(res.Body)
	res.Body.Close()
	json.Unmarshal([]byte(txt), &loc)
	return loc, nil
}

func LocationPrinter(loc *Location) {
	for _, value := range loc.Results {
		fmt.Println()
		fmt.Print(value.Name)
	}
	fmt.Println()
}
