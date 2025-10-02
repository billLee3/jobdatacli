package main

import "fmt"

func commandHelp(cfg *config, args ...string) error {
	fmt.Println()
	fmt.Println("Welcome to CLI Job Search!")
	fmt.Println("--------------------------")
	fmt.Println("There are usage limits depending on which commands are used")
	fmt.Println()
	for _, cmd := range getCommands() {
		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
		fmt.Printf("    -usage: %s\n", cmd.usagelimit)
	}
	fmt.Println()
	return nil
}
