package piscine

import "github.com/01-edu/z01"

func EightQueens() {
	var positions [8]int
	solve(0, &positions)
}

func solve(col int, positions *[8]int) {
	if col == 8 {
		printSolution(*positions)
		return
	}
	for row := 1; row <= 8; row++ {
		if isSafe(row, col, *positions) {
			positions[col] = row
			solve(col+1, positions)
		}
	}
}

func isSafe(row, col int, positions [8]int) bool {
	for c := 0; c < col; c++ {
		r := positions[c]
		if r == row || abs(r-row) == abs(c-col) {
			return false
		}
	}
	return true
}

func printSolution(positions [8]int) {
	for _, row := range positions {
		z01.PrintRune(rune(row + '0'))
	}
	z01.PrintRune('\n')
}

func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}
