package student

func Compare(a, b string) int {
	runesA := []rune(a)
	runesB := []rune(b)
	minLen := len(runesA)
	if len(runesB) < minLen {
		minLen = len(runesB)
	}
	for i := 0; i < minLen; i++ {
		if a[i] != b[i] {
			if a[i] < b[i] {
				return -1
			} else {
				return 1
			}
		}
	}
	if len(a) == len(b) {
		return 0
	} else if len(a) < len(b) {
		return -1
	} else {
		return 1
	}
}
