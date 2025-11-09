package student

func ActiveBits(n int) int {
	count := 0

	// Перебираем все биты числа
	for n > 0 {
		// Если текущий бит равен 1, увеличиваем счетчик
		if n&1 == 1 {
			count++
		}

		// Сдвигаем число на 1 бит вправо
		n >>= 1
	}

	return count
}
