package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		return
	}

	upper := false
	if args[0] == "--upper" {
		upper = true
		args = args[1:]
	}

	for _, arg := range args {
		n := atoi(arg)
		if n < 1 || n > 26 {
			z01.PrintRune(' ')
			continue
		}

		var letter rune
		if upper {
			letter = rune('A' + n - 1)
		} else {
			letter = rune('a' + n - 1)
		}
		z01.PrintRune(letter)
	}
	z01.PrintRune('\n')
}

// atoi — простая реализация без strconv
func atoi(s string) int {
	res := 0
	for _, ch := range s {
		if ch < '0' || ch > '9' {
			return -1
		}
		res = res*10 + int(ch-'0')
	}
	return res
}
