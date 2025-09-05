package game

import (
	"math/rand"
	"time"
)

// Board represents the Sudoku board.
type Board [9][9]int

// SolvedBoard is a copy of the fully solved board.
type SolvedBoard [9][9]int

// New generates a new Sudoku puzzle.
// It returns the puzzle board and the fully solved board.
func New() (Board, SolvedBoard) {
	// Seed the random number generator
	s := rand.NewSource(time.Now().UnixNano())
    r := rand.New(s)

	board := Board{}
	solve(&board, r)

	solved := SolvedBoard(board) // Save the solved state

	// Remove numbers to create the puzzle.
	// The number of cells to remove determines the difficulty.
	// Let's start with a medium difficulty, removing ~45 cells.
	attempts := 45
	for i := 0; i < attempts; {
		row := r.Intn(9)
		col := r.Intn(9)
		if board[row][col] != 0 {
			board[row][col] = 0
			i++
		}
	}

	return board, solved
}

// IsValid checks if placing a number in a given cell is valid.
func IsValid(board *Board, row, col, num int) bool {
	// Check row
	for i := 0; i < 9; i++ {
		if board[row][i] == num {
			return false
		}
	}

	// Check column
	for i := 0; i < 9; i++ {
		if board[i][col] == num {
			return false
		}
	}

	// Check 3x3 box
	startRow, startCol := row-row%3, col-col%3
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if board[i+startRow][j+startCol] == num {
				return false
			}
		}
	}

	return true
}

// IsComplete checks if the board is fully and correctly solved.
func (b *Board) IsComplete(solved *SolvedBoard) bool {
	for r := 0; r < 9; r++ {
		for c := 0; c < 9; c++ {
			if b[r][c] != solved[r][c] {
				return false
			}
		}
	}
	return true
}

// solve is a helper function that solves the Sudoku board using backtracking.
func solve(board *Board, r *rand.Rand) bool {
	emptyRow, emptyCol, found := findEmpty(board)
	if !found {
		return true // No empty cells, board is solved
	}

	// Try numbers 1-9 in a random order
	numbers := []int{1, 2, 3, 4, 5, 6, 7, 8, 9}
	r.Shuffle(len(numbers), func(i, j int) {
		numbers[i], numbers[j] = numbers[j], numbers[i]
	})

	for _, num := range numbers {
		if IsValid(board, emptyRow, emptyCol, num) {
			board[emptyRow][emptyCol] = num

			if solve(board, r) {
				return true
			}

			// Backtrack
			board[emptyRow][emptyCol] = 0
		}
	}

	return false
}

// findEmpty finds the next empty cell in the board.
func findEmpty(board *Board) (int, int, bool) {
	for r := 0; r < 9; r++ {
		for c := 0; c < 9; c++ {
			if board[r][c] == 0 {
				return r, c, true
			}
		}
	}
	return 0, 0, false
}

// Hint provides a hint by filling one empty cell with the correct number.
// It returns true if a hint was provided, and false if the board is already full.
func (b *Board) Hint(solved *SolvedBoard) bool {
	// Find all empty cells
	var emptyCells [][2]int
	for r := 0; r < 9; r++ {
		for c := 0; c < 9; c++ {
			if (*b)[r][c] == 0 {
				emptyCells = append(emptyCells, [2]int{r, c})
			}
		}
	}

	// If there are no empty cells, do nothing
	if len(emptyCells) == 0 {
		return false
	}

	// Pick a random empty cell
	s := rand.NewSource(time.Now().UnixNano())
    r := rand.New(s)
	cell := emptyCells[r.Intn(len(emptyCells))]
	row, col := cell[0], cell[1]

	// Fill it with the correct number from the solved board
	(*b)[row][col] = solved[row][col]
    return true
}
