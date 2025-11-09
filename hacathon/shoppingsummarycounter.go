package student

func ShoppingSummaryCounter(str string) map[string]int {
	// Создаем карту для хранения подсчета товаров
	itemCount := make(map[string]int)

	// Разделяем строку на слова, игнорируя лишние пробелы
	var currentItem string
	for i := 0; i < len(str); i++ {
		ch := str[i]

		if ch == ' ' { // Если пробел, то это разделитель слов
			// Если текущий товар не пустой, добавляем его в карту
			if currentItem != "" {
				itemCount[currentItem]++
				currentItem = "" // Сбрасываем текущий товар
			}
		} else {
			// Строим текущее слово
			currentItem += string(ch)
		}
	}

	// После окончания строки добавляем последний товар в карту, если он не пустой
	if currentItem != "" {
		itemCount[currentItem]++
	}

	// Возвращаем результат
	return itemCount
}
