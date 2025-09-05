package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"text-adventure/game"
)

func main() {
	fmt.Println("Welcome to the Text Adventure!")
	fmt.Println("--------------------------------")

	// Set up the game
	g := game.NewGame()

	// Print the starting room description
	fmt.Println(g.Player.CurrentRoom.Description)

	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print("> ")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		if input == "quit" {
			fmt.Println("Thanks for playing!")
			break
		}

		// Process command will go here
		fmt.Println("You said:", input)
	}
}