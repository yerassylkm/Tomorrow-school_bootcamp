package student

func ShoppingListSort(slice []string) []string {
	n := len(slice)
	for i := 0; i < n; i++ {
		min := i
		for j := i + 1; j < n; j++ {
			if len(slice[j]) < len(slice[min]) {
				min = j
			}
		}
		if min != i {
			slice[i], slice[min] = slice[min], slice[i]
		}
	}
	return slice
}
