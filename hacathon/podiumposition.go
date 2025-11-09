package student

func PodiumPosition(podium [][]string) [][]string {
	// Проверяем, что длина среза podium не меньше 4, чтобы избежать ошибок выхода за пределы
	if len(podium) < 4 {
		// Если элементов меньше 4, то возвращаем его в том же порядке
		return podium
	}

	// Меняем порядок мест с 4th -> 1st, 3rd -> 2nd, 2nd -> 3rd, 1st -> 4th
	return [][]string{
		podium[3], // 1st Place
		podium[2], // 2nd Place
		podium[1], // 3rd Place
		podium[0], // 4th Place
	}
}
