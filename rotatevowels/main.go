package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	args := os.Args[1:]

	if len(args) == 0 {
		z01.PrintRune('\n')
		return
	}

	all := ""
	for i, a := range args {
		all += a
		if i != len(args)-1 {
			all += " "
		}
	}

	vowels := []rune{}
	for _, r := range all {
		if isVowel(r) {
			vowels = append(vowels, r)
		}
	}

	for i, j := 0, len(vowels)-1; i < j; i, j = i+1, j-1 {
		vowels[i], vowels[j] = vowels[j], vowels[i]
	}

	index := 0
	for _, r := range all {
		if isVowel(r) {
			z01.PrintRune(vowels[index])
			index++
		} else {
			z01.PrintRune(r)
		}
	}
	z01.PrintRune('\n')
}

func isVowel(r rune) bool {
	return r == 'a' || r == 'e' || r == 'i' || r == 'o' || r == 'u' ||
		r == 'A' || r == 'E' || r == 'I' || r == 'O' || r == 'U'
}
