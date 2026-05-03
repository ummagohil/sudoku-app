package main

import "math/rand"

// generateSolved creates a fully solved, randomised sudoku grid using
// backtracking. The diagonal 3×3 boxes are filled independently first
// (they share no row or column), which primes the solver quickly.
func generateSolved() [9][9]int {
	var grid [9][9]int
	for box := 0; box < 3; box++ {
		fillBox(&grid, box*3, box*3)
	}
	solveSudoku(&grid)
	return grid
}

func fillBox(grid *[9][9]int, startRow, startCol int) {
	nums := rand.Perm(9)
	idx := 0
	for r := 0; r < 3; r++ {
		for c := 0; c < 3; c++ {
			grid[startRow+r][startCol+c] = nums[idx] + 1
			idx++
		}
	}
}

func isValid(grid *[9][9]int, row, col, num int) bool {
	for c := 0; c < 9; c++ {
		if grid[row][c] == num {
			return false
		}
	}
	for r := 0; r < 9; r++ {
		if grid[r][col] == num {
			return false
		}
	}
	br, bc := (row/3)*3, (col/3)*3
	for r := 0; r < 3; r++ {
		for c := 0; c < 3; c++ {
			if grid[br+r][bc+c] == num {
				return false
			}
		}
	}
	return true
}

// solveSudoku fills empty cells using randomised backtracking so each
// call produces a different solved grid.
func solveSudoku(grid *[9][9]int) bool {
	for r := 0; r < 9; r++ {
		for c := 0; c < 9; c++ {
			if grid[r][c] == 0 {
				for _, n := range rand.Perm(9) {
					num := n + 1
					if isValid(grid, r, c, num) {
						grid[r][c] = num
						if solveSudoku(grid) {
							return true
						}
						grid[r][c] = 0
					}
				}
				return false
			}
		}
	}
	return true
}

// generatePuzzle returns a (puzzle, solution) pair. ~40 cells are
// removed from the solution to make a medium-difficulty puzzle.
func generatePuzzle() ([9][9]int, [9][9]int) {
	solution := generateSolved()
	puzzle := solution

	positions := rand.Perm(81)
	for i := 0; i < 40 && i < len(positions); i++ {
		r, c := positions[i]/9, positions[i]%9
		puzzle[r][c] = 0
	}

	return puzzle, solution
}
