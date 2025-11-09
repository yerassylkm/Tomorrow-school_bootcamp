package student

func Abort(a, b, c, d, e int) int {
	// Initialize variables to represent the numbers
	numbers := [5]int{a, b, c, d, e}

	// Compare and find the middle value manually
	// We need to find the third largest value, which will be the median
	for i := 0; i < 4; i++ {
		for j := i + 1; j < 5; j++ {
			if numbers[i] > numbers[j] {
				// Swap values
				numbers[i], numbers[j] = numbers[j], numbers[i]
			}
		}
	}

	// Return the third element, which is the median
	return numbers[2]
}
