package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type Pokemon_encounters struct {
	Pokemons []Pokemon_t `json:"pokemon_encounters"`
}

type Pokemon_t struct {
	Pokemon Pokemon_st `json:"pokemon"`
}

type Pokemon_st struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

func commandExplorer(cfg *config) error {

	baseUrl := "https://pokeapi.co/api/v2/location-area/"
	var fullUrl string
	var body []byte
	if cfg.argu != "" {
		fullUrl = baseUrl + cfg.argu

		// if cache?
		if cachedData, ok := cfg.cache.Get(fullUrl); ok {
			body = cachedData
		} else {
			// make request
			res, err := http.Get(fullUrl)
			if err != nil {
				return fmt.Errorf("explorer wrong, %v", err)
			}

			body, err = io.ReadAll(res.Body)
			if err != nil {
				return fmt.Errorf("something wrong in read body,%v", err)
			}

			// write to cache
			cfg.cache.Add(fullUrl, body)
		}

		// easy for test
		// decoder := json.NewDecoder(res.Body)
		// defer res.Body.Close()

		var pe Pokemon_encounters
		// err = decoder.Decode(&pe)
		// if err != nil {
		// 	return fmt.Errorf("explorer wrong json, %v", err)
		// }
		err := json.Unmarshal(body, &pe)
		if err != nil {
			return fmt.Errorf("something wrong in extract json,%v", err)
		}
		for _, item := range pe.Pokemons {
			fmt.Println(item.Pokemon.Name)
		}

	} else {
		return fmt.Errorf("something wrong with arugs")
	}

	return nil
}
