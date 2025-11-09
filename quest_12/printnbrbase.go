package student

import "github.com/01-edu/z01"

func PrintNbrBase(nbr int, base string) {
	if !isValidBase(base) {
		z01.PrintRune('N')
		z01.PrintRune('V')
		return
	}

	baseLen := len(base)

	if nbr < 0 {
		z01.PrintRune('-')
		if nbr == -9223372036854775808 {
			printBaseRecursive(uint64(-int64(nbr+1))+1, base, baseLen)
			return
		}
		nbr = -nbr
	}

	printBaseRecursive(uint64(nbr), base, baseLen)
}

func printBaseRecursive(n uint64, base string, baseLen int) {
	if n >= uint64(baseLen) {
		printBaseRecursive(n/uint64(baseLen), base, baseLen)
	}
	z01.PrintRune(rune(base[n%uint64(baseLen)]))
}

func isValidBase(base string) bool {
	if len(base) < 2 {
		return false
	}

	seen := make(map[rune]bool)
	for _, r := range base {
		if r == '+' || r == '-' || seen[r] {
			return false
		}
		seen[r] = true
	}
	return true
}
