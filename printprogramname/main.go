package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	programName := os.Args[0]

	lastSlash := -1
	for i, r := range programName {
		if r == '/' {
			lastSlash = i
		}
	}
	programName = programName[lastSlash+1:]

	for _, r := range programName {
		z01.PrintRune(r)
	}
	z01.PrintRune('\n')
}
