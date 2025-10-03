package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/billLee3/jobdata/internal/museapi"
)

// cfg will have both the # to the next page on a search criteria and the previous number
type config struct {
	museapi museapi.Client
	//Next Page
	//Last Page

}

func startRepl(cfg *config) {
	reader := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("JobSearch> ")
		reader.Scan()
		words := cleanInput(reader.Text())
		if len(words) == 0 {
			continue
		}

		commandName := words[0]
		args := []string{}
		if len(words) > 1 {
			args = words[1:]
		}

		command, exists := getCommands()[commandName]
		if exists {
			err := command.callback(cfg, args...)
			if err != nil {
				fmt.Println(err)
			}
			continue
		} else {
			fmt.Println("Unknown command")
			continue
		}
	}
}

func cleanInput(text string) []string {
	output := strings.ToLower(text)
	words := strings.Fields(output)
	return words
}

type cliCommand struct {
	name        string
	description string
	usagelimit  string
	callback    func(*config, ...string) error
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"help": {
			name:        "help",
			description: "Displays a help message",
			usagelimit:  "Unlimited",
			callback:    commandHelp,
		},
		"exit": {
			name:        "exit",
			description: "Exits the cli interface",
			usagelimit:  "Unlimited",
			callback:    commandExit,
		},
		"search": {
			name:        "search muse api (category, location)",
			description: "Searches for jobs in the Muse API",
			usagelimit:  "500 times per hour",
			callback:    commandSearchMuse,
		},
	}
}
