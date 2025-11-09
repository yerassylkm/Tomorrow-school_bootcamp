package student

import "github.com/01-edu/z01"

func PrintNbrInOrder(n int) {
	if n < 0 {
		return
	}

	digits := [10]int{}
	if n == 0 {
		digits[0] = 1
	} else {
		for n > 0 {
			d := n % 10
			digits[d]++
			n /= 10
		}
	}

	for i := 0; i <= 9; i++ {
		for j := 0; j < digits[i]; j++ {
			z01.PrintRune(rune('0' + i))
		}
	}
}
