package student

import "github.com/01-edu/z01"

func DealAPackOfCards(deck []int) {
	// Для каждого игрока (Player 1, Player 2, Player 3, Player 4)
	for i := 0; i < 4; i++ {
		// Печатаем имя игрока
		printPlayer(i + 1)

		// Печатаем карты для каждого игрока
		for j := 0; j < 3; j++ {
			// Печатаем каждую карту
			printCard(deck[i*3+j])

			// Если это не последняя карта игрока, добавляем запятую
			if j < 2 {
				printComma()
			}
		}
		// Печатаем новую строку после карт каждого игрока
		printNewline()
	}
}

// Функция для печати имени игрока
func printPlayer(playerNum int) {
	str := "Player " + string('1'+playerNum-1) + ": "
	for i := 0; i < len(str); i++ {
		z01.PrintRune(rune(str[i]))
	}
}

// Функция для печати карты
func printCard(card int) {
	str := string(card) // Строка карты
	for i := 0; i < len(str); i++ {
		z01.PrintRune(rune(str[i]))
	}
}

// Функция для печати запятой
func printComma() {
	z01.PrintRune(',')
}

// Функция для перехода на новую строку
func printNewline() {
	z01.PrintRune('\n')
}
