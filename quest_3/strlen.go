package piscine

func StrLen(s string) int {
	count := 0
	for range s { // перебираем каждый rune в строке
		count++
	}
	return count
}
