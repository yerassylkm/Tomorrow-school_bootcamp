package student

func Split(s, sep string) []string {
	var result []string
	word := ""
	sepLen := len(sep)

	for i := 0; i < len(s); {
		// Проверяем, начинается ли здесь разделитель
		if i+sepLen <= len(s) && s[i:i+sepLen] == sep {
			// Добавляем накопленное слово, если оно есть
			result = append(result, word)
			word = ""
			i += sepLen // пропускаем разделитель
		} else {
			word += string(s[i])
			i++
		}
	}

	// Добавляем последнее слово
	result = append(result, word)
	return result
}
