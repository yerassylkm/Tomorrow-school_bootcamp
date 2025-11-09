package main

import (
	"fmt"
	"os"
)

func main() {
	// Перебираем все аргументы, начиная с индекса 1 (индекс 0 — это имя программы)
	for _, arg := range os.Args[1:] {
		// Проверяем, совпадает ли аргумент с одним из нужных значений
		if arg == "01" || arg == "galaxy" || arg == "galaxy 01" {
			// Выводим Alert!!!, если нашли совпадение
			fmt.Println("Alert!!!")
			return
		}
	}
}
