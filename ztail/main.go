package main

import (
	"fmt"
	"os"
)

func main() {
	args := os.Args[1:]

	if len(args) < 3 || args[0] != "-c" {
		fmt.Println("Usage: go run . -c <number> <file1> [file2] ...")
		os.Exit(1)
	}

	var n int
	_, err := fmt.Sscanf(args[1], "%d", &n)
	if err != nil || n < 0 {
		fmt.Println("Invalid number for -c option")
		os.Exit(1)
	}

	files := args[2:]
	errorOccurred := false
	printedAny := false // true, если уже был выведен какой-либо текст (ошибка или содержимое)

	for _, name := range files {
		data, err := os.ReadFile(name)
		if err != nil {
			fmt.Println(err)
			errorOccurred = true
			printedAny = true
			continue
		}

		// если несколько файлов — печатаем заголовок перед содержимым
		if len(files) > 1 {
			if printedAny {
				fmt.Println()
			}
			fmt.Printf("==> %s <==\n", name)
		}

		// берём последние n байт (если n больше длины — берём весь файл)
		if len(data) > n {
			data = data[len(data)-n:]
		}
		fmt.Print(string(data))

		printedAny = true
	}

	if errorOccurred {
		os.Exit(1)
	}
}
