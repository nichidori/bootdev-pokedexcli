package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	config := config{}

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()

		input := scanner.Text()
		inputs := cleanInput(input)

		if len(inputs) == 0 {
			continue
		}

		command, ok := supportedCommands[inputs[0]]
		if !ok {
			fmt.Println("Unknown command")
			continue
		}

		err := command.callback(&config, inputs[1:])
		if err != nil {
			fmt.Printf("%v\n", err)
		}

	}
}
