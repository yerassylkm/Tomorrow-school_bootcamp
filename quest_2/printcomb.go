package student

import "github.com/01-edu/z01"

func PrintComb() {
	digits := "0123456789"

	for a := 0; a <= 7; a++ {
		for b := a + 1; b <= 8; b++ {
			for c := b + 1; c <= 9; c++ {
				da := digits[a] // byte
				db := digits[b]
				dc := digits[c]

				// приведение вынесено в отдельные переменные
				ra := rune(da)
				rb := rune(db)
				rc := rune(dc)

				z01.PrintRune(ra)
				z01.PrintRune(rb)
				z01.PrintRune(rc)

				if !(a == 7 && b == 8 && c == 9) {
					z01.PrintRune(',')
					z01.PrintRune(' ')
				}
			}
		}
	}
	z01.PrintRune('\n')
}
