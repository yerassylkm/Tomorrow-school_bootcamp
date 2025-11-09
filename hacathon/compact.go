package student

func Compact(ptr *[]string) int {
	// Получаем указатель на срез
	slice := *ptr

	// Индекс для нового среза, в который будут добавляться непустые строки
	newIndex := 0

	// Проходим по всем элементам среза
	for _, item := range slice {
		if item != "" { // Если строка непустая, добавляем её на новый индекс
			slice[newIndex] = item
			newIndex++
		}
	}

	// Обрезаем срез до нужной длины
	*ptr = slice[:newIndex]

	// Возвращаем количество оставшихся элементов
	return newIndex
}
