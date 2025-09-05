package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sudoku/game"
)

var (
	puzzleBoard  game.Board
	solvedBoard  game.SolvedBoard
	initialBoard game.Board
)

func main() {
	startNewGame()
	runGameLoop()
}

func startNewGame() {
	puzzleBoard, solvedBoard = game.New()
	// Keep a copy of the initial board to prevent overwriting puzzle numbers
	initialBoard = puzzleBoard
	printBoard()
}

func printBoard() {
	fmt.Println("\n+-------+-------+-------+")
	for r := 0; r < 9; r++ {
		if r > 0 && r%3 == 0 {
			fmt.Println("|-------+-------+-------|")
		}
		fmt.Print("| ")
		for c := 0; c < 9; c++ {
			if c > 0 && c%3 == 0 {
				fmt.Print("| ")
			}
			if puzzleBoard[r][c] == 0 {
				fmt.Print(". ")
			} else {
				fmt.Printf("%d ", puzzleBoard[r][c])
			}
		}
		fmt.Println("|")
	}
	fmt.Println("+-------+-------+-------+")
	fmt.Println("Type 'help' for commands.")
}

func printHelp() {
	fmt.Println("\nAvailable commands:")
	fmt.Println("  play <row> <col> <num>  - Place a number on the board (e.g., 'play 3 4 8').")
	fmt.Println("  hint                    - Get a hint for one empty cell.")
	fmt.Println("  new                     - Start a new game.")
	fmt.Println("  help                    - Show this help message.")
	fmt.Println("  quit / exit             - Exit the game.")
}

func runGameLoop() {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("> ")
		if !scanner.Scan() {
			break
		}

		input := strings.TrimSpace(scanner.Text())
		parts := strings.Fields(input)

		if len(parts) == 0 {
			continue
		}

		command := strings.ToLower(parts[0])

		switch command {
		case "quit", "exit":
			fmt.Println("Thanks for playing!")
			return
		case "new":
			fmt.Println("Starting a new game...")
			startNewGame()
			continue
		case "help":
			printHelp()
			continue
		case "hint":
			if puzzleBoard.Hint(&solvedBoard) {
				fmt.Println("Hint provided!")
				printBoard()
				// Check for win condition
				if puzzleBoard.IsComplete(&solvedBoard) {
					fmt.Println("\nCongratulations! You solved the puzzle!")
					fmt.Println("Starting a new game...")
					startNewGame()
				}
			} else {
				fmt.Println("Board is already full. No hints to give.")
			}
			continue
		case "play":
			if len(parts) != 4 {
				fmt.Println("Invalid input. Please use 'play row col num' format (e.g., 'play 3 4 8').")
				continue
			}

			row, err1 := strconv.Atoi(parts[1])
			col, err2 := strconv.Atoi(parts[2])
			num, err3 := strconv.Atoi(parts[3])

			if err1 != nil || err2 != nil || err3 != nil || row < 1 || row > 9 || col < 1 || col > 9 || num < 1 || num > 9 {
				fmt.Println("Invalid input. Row, column, and number must be between 1 and 9.")
				continue
			}

			// Adjust to 0-based index
			r, c := row-1, col-1

			if initialBoard[r][c] != 0 {
				fmt.Println("Cannot change the initial puzzle numbers.")
				continue
			}

			// Check if the number is correct based on the solved board
			if solvedBoard[r][c] != num {
				fmt.Println("Incorrect number for that cell. Try again.")
				continue
			}

			// If we reach here, the move is correct.
			puzzleBoard[r][c] = num
			printBoard()

			// Check for win condition
			if puzzleBoard.IsComplete(&solvedBoard) {
				fmt.Println("\nCongratulations! You solved the puzzle!")
				fmt.Println("Starting a new game...")
				startNewGame()
			}

		default:
			fmt.Println("Unknown command. Type 'help' for a list of commands.")
		}
	}

		if err := scanner.Err(); err != nil {
			fmt.Fprintln(os.Stderr, "Error reading input:", err)
		}
}

		
