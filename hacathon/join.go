package student

func Join(strs []string, sep string) string {
	// Начинаем с пустой строки для результата
	result := ""

	// Перебираем все строки в срезе
	for i, str := range strs {
		// Добавляем строку в результат
		result += str

		// Если это не последняя строка, добавляем разделитель
		if i < len(strs)-1 {
			result += sep
		}
	}

	// Возвращаем результирующую строку
	return result
}
