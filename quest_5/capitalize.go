package student

func Capitalize(s string) string {
	runes := []rune(s)
	inWord := false

	for i, r := range runes {
		if isAlnum(r) {
			if !inWord {
				// начало нового слова → делаем заглавную
				if r >= 'a' && r <= 'z' {
					runes[i] = r - 32
				}
				inWord = true
			} else {
				// продолжаем слово → делаем строчной
				if r >= 'A' && r <= 'Z' {
					runes[i] = r + 32
				}
			}
		} else {
			inWord = false
		}
	}
	return string(runes)
}

func isAlnum(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')
}
