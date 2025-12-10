package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type AreaLocationResult struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

type AreaLocation struct {
	Count    int                  `json:"count"`
	Next     string               `json:"next"`
	Previous string               `json:"previous"`
	Results  []AreaLocationResult `json:"results"`
}

var areaLocationAPI string

// main command
func commandMapMain(cfg *config) error {
	var body []byte
	// var tempLocation AreaLocation
	// Check if we have cached data for this URL
	if cachedData, ok := cfg.cache.Get(areaLocationAPI); ok {
		// Use cached data
		body = cachedData
	} else {
		// Make HTTP request
		res, err := http.Get(areaLocationAPI)
		if err != nil {
			return fmt.Errorf("something wrong with getting data, %v", err)
		}
		defer res.Body.Close()

		// Read the response body
		// We need to read the entire body to cache it, so we can't use NewDecoder directly on res.Body
		// Instead, read into a buffer, then decode from buffer, and store buffer in cache.
		// For simplicity and to match the provided snippet's intent, we'll decode, then re-marshal.
		// A more efficient way would be to read the body into bytes directly and then decode/cache.

		// Read the response body into a temporary struct to get Next/Previous and Results

		// decoder := json.NewDecoder(res.Body)
		// err = decoder.Decode(&tempLocation)
		body, err = io.ReadAll(res.Body)
		if err != nil {
			return fmt.Errorf("something wrong with decoding data from HTTP response, %v", err)
		}

		// Marshal back to JSON to store in cache
		// body, err = json.Marshal(tempLocation)
		// if err != nil {
		// 	return fmt.Errorf("something wrong with marshaling data for cache, %v", err)
		// }

		// Add to cache
		cfg.cache.Add(areaLocationAPI, body)
	}

	// Decode the body (either from cache or fresh request)
	var location AreaLocation
	err := json.Unmarshal(body, &location)
	if err != nil {
		return fmt.Errorf("something wrong with unmarshaling data, %v", err)
	}

	// update next,prev
	cfg.next = location.Next
	cfg.previous = location.Previous

	for _, item := range location.Results {
		fmt.Println(item.Name)
	}

	return nil
}

// config next
func commandMap(cfg *config) error {
	if cfg.next == "" {
		areaLocationAPI = "https://pokeapi.co/api/v2/location-area/"
	} else {
		areaLocationAPI = cfg.next
	}

	err := commandMapMain(cfg)
	if err != nil {
		return fmt.Errorf("something wrong with getting data, %v", err)
	}
	return nil
}

// config prev
func commandMapB(cfg *config) error {
	if cfg.previous == "" {
		fmt.Println("you're on the first page")
		return nil
	} else {
		areaLocationAPI = cfg.previous
	}
	err := commandMapMain(cfg)
	if err != nil {
		return fmt.Errorf("something wrong with getting data, %v", err)
	}

	return nil
}
