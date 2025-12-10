package main

import "fmt"

func commandInspect(cfg *config) error {
	name := cfg.argu

	pokemon, ok := pokedex[name]
	if !ok {
		return fmt.Errorf("%s", "没有抓到查个屁啊\n")
	}

	fmt.Println("Name:", pokemon.Name)
	fmt.Println("Height:", pokemon.Height)
	fmt.Println("Weight:", pokemon.Weight)
	fmt.Println("Stats:")
	// fmt.Println(" -hp: ", pokemon.Stats_Detail[0].Base_stat)
	for _, item := range pokemon.Stats_Detail {
		fmt.Printf("  -%s: %v\n", item.Stat.Name, item.Base_stat)
	}

	fmt.Println("Types:")
	for _, item := range pokemon.Types {
		fmt.Printf("  - %s\n", item.Type_detail.Name)
	}
	return nil
}
