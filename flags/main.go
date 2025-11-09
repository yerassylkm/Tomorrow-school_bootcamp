package main

import (
	"fmt"
	"os"
)

func main() {
	args := os.Args[1:]

	// Если аргументов нет или запрошена помощь
	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" {
		printHelp()
		return
	}

	insertStr := ""
	order := false
	mainStr := ""

	for _, arg := range args {
		// Проверяем флаги вручную, без дополнительных пакетов
		if len(arg) > 9 && arg[:9] == "--insert=" {
			insertStr = arg[9:]
		} else if len(arg) > 3 && arg[:3] == "-i=" {
			insertStr = arg[3:]
		} else if arg == "--order" || arg == "-o" {
			order = true
		} else {
			mainStr = arg
		}
	}

	result := mainStr + insertStr

	if order {
		result = sortRunes(result)
	}

	fmt.Println(result)
}

// Сортировка пузырьком (ASCII порядок)
func sortRunes(s string) string {
	runes := []rune(s)
	for i := 0; i < len(runes)-1; i++ {
		for j := 0; j < len(runes)-i-1; j++ {
			if runes[j] > runes[j+1] {
				runes[j], runes[j+1] = runes[j+1], runes[j]
			}
		}
	}
	return string(runes)
}

// Вывод подсказки — таб перед описанием флага (\t )
func printHelp() {
	fmt.Println("--insert")
	fmt.Println("  -i")
	fmt.Println("\t This flag inserts the string into the string passed as argument.")
	fmt.Println("--order")
	fmt.Println("  -o")
	fmt.Println("\t This flag will behave like a boolean, if it is called it will order the argument.")
}
