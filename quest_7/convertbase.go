package student

func ConvertBase(nbr, baseFrom, baseTo string) string {
	// Сначала переводим в десятичную систему
	n := toDecimal(nbr, baseFrom)
	// Потом из десятичной в нужную
	return fromDecimal(n, baseTo)
}

func toDecimal(nbr, base string) int {
	baseLen := len(base)
	result := 0

	for _, r := range nbr {
		index := 0
		// Находим индекс символа в base
		for i, b := range base {
			if r == b {
				index = i
				break
			}
		}
		result = result*baseLen + index
	}
	return result
}

func fromDecimal(n int, base string) string {
	if n == 0 {
		return string(base[0])
	}

	baseLen := len(base)
	result := ""

	for n > 0 {
		remainder := n % baseLen
		result = string(base[remainder]) + result
		n /= baseLen
	}
	return result
}
