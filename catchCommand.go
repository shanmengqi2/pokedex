package main

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/http"
)

var pokedex = make(map[string]SinglePokemon)

type BaseStat struct {
	Base_stat int `json:"base_stat"`
	Stat      struct {
		Name string `json:"name"`
	} `json:"stat"`
}

type Types_detail struct {
	Type_detail struct {
		Name string `json:"name"`
	} `json:"type"`
}

type SinglePokemon struct {
	Base_experience int            `json:"base_experience"`
	Name            string         `json:"name"`
	Height          int            `json:"height"`
	Weight          int            `json:"weight"`
	Stats_Detail    []BaseStat     `json:"stats"`
	Types           []Types_detail `json:"types"`
}

func calcProbability(baseExperience int) float64 {
	// 经验越高，概率越低: 100% - (baseExperience * 0.1%)
	// 你可以根据需求调整衰减系数
	raw := 1.0 - float64(baseExperience)*0.005

	// 限定范围到 [0.05, 0.999999]
	if raw < 0.05 {
		raw = 0.05
	}
	if raw >= 1.0 {
		raw = 0.999999
	}
	return raw
}

func tryWithProbability(p float64) bool {
	return rand.Float64() < p
}

func commandCatch(cfg *config) error {
	baseUrl := "https://pokeapi.co/api/v2/pokemon/"
	if cfg.argu == "" {
		return fmt.Errorf("no name, try again")
	}

	fmt.Println("Throwing a Pokeball at " + cfg.argu + "...")

	fullUrl := baseUrl + cfg.argu
	res, err := http.Get(fullUrl)
	if err != nil {
		return fmt.Errorf("requesting pokemon info failed...%v", err)
	}

	defer res.Body.Close()

	var poke SinglePokemon
	decoder := json.NewDecoder(res.Body)
	err = decoder.Decode(&poke)
	if err != nil {
		return fmt.Errorf("getting base_experience error, %v", err)
	}
	base_experience := poke.Base_experience

	catchRate := calcProbability(base_experience)
	isCatched := tryWithProbability(catchRate)

	if isCatched {
		fmt.Println(cfg.argu + " was caught!")
		pokedex[poke.Name] = poke

		// test
		fmt.Println(pokedex[poke.Name].Types[0].Type_detail.Name)
	} else {
		fmt.Println(cfg.argu + " escaped!")
	}

	return nil
}
