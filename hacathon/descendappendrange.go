package student

func DescendAppendRange(max, min int) []int {
	// Проверяем, если max <= min, возвращаем пустой срез
	if max <= min {
		return []int{}
	}

	// Инициализируем пустой срез
	var result []int

	// Добавляем числа от max до min (min исключается)
	for i := max; i > min; i-- {
		result = append(result, i)
	}

	return result
}
