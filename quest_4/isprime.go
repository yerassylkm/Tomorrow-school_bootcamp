package student

func IsPrime(nb int) bool {
	if nb < 2 {
		return false
	}
	i := 2
	for i <= nb/i {
		if nb%i == 0 {
			return false
		}
		i++
	}
	return true
}
