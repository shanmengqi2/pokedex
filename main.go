package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	"github/shanmengqi2/pokedex/internal/pokecache"
)

var Commands map[string]cliCommand

type cliCommand struct {
	name        string
	description string
	callback    func(*config) error
}

type config struct {
	next     string
	previous string
	cache    *pokecache.Cache
	argu     string
}

func commandExit(cfg *config) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(cfg *config) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Printf("Usage:\n\n")
	for _, value := range Commands {
		fmt.Println(value.name + ": " + value.description)
	}
	return nil
}

func commandPokedex(cfg *config) error {
	fmt.Println("Your Pokedex:")
	for _, value := range pokedex {
		fmt.Println(" - ", value.Name)
	}
	return nil
}

func main() {
	cfg := &config{
		next:     "",
		previous: "",
		cache:    pokecache.NewCache(5 * time.Minute),
	}

	Commands = map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Displays locations",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Displays previous loactions",
			callback:    commandMapB,
		},
		"explore": {
			name:        "explore",
			description: "explore <area name>",
			callback:    commandExplorer,
		},
		"catch": {
			name:        "catch",
			description: "catch <pokemon name>",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "inspect <caught pokemon name>",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "list all caught pokemon",
			callback:    commandPokedex,
		},
	}

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := scanner.Text()
		// command := strings.Fields(strings.ToLower(input))[0]
		if err := scanner.Err(); err != nil {
			fmt.Fprintln(os.Stderr, "reading standard input:", err)
		}
		// fmt.Printf("Your command was: %s\n", command)

		// extract command / argu
		fields := strings.Fields(strings.ToLower(input))
		comm := fields[0]
		if len(fields) > 1 {
			cfg.argu = fields[1]
		} else {
			cfg.argu = ""
		}

		if command, ok := Commands[comm]; !ok {
			fmt.Println("Unknown command")
		} else {
			err := command.callback(cfg)
			if err != nil {
				fmt.Printf("Something is wrong: %v", err)
			}
		}

	}

}
