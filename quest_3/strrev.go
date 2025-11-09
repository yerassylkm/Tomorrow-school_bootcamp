package piscine

func StrRev(s string) string {
	runes := []rune(s) // конвертируем строку в срез rune
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i] // меняем элементы местами
	}
	return string(runes) // возвращаем новую строку
}
