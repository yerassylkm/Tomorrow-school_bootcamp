package main

import "os"

const (
	maxInt64 = 9223372036854775807
	minInt64 = -9223372036854775808
)

func main() {
	if len(os.Args) != 4 {
		return
	}

	aStr := os.Args[1]
	op := os.Args[2]
	bStr := os.Args[3]

	a, okA := AtoiSafe(aStr)
	b, okB := AtoiSafe(bStr)
	if !okA || !okB {
		return
	}

	var res int64
	var ok bool

	switch op {
	case "+":
		res, ok = safeAdd(a, b)
	case "-":
		res, ok = safeSub(a, b)
	case "*":
		res, ok = safeMul(a, b)
	case "/":
		if b == 0 {
			PrintStr("No division by 0\n")
			return
		}
		if a == minInt64 && b == -1 {
			return
		}
		res = a / b
		ok = true
	case "%":
		if b == 0 {
			PrintStr("No modulo by 0\n")
			return
		}
		res = a % b
		ok = true
	default:
		return
	}

	if !ok {
		return
	}

	PrintNbr(res)
	PrintStr("\n")
}

// ---------- арифметика ----------

func safeAdd(a, b int64) (int64, bool) {
	if b > 0 && a > maxInt64-b {
		return 0, false
	}
	if b < 0 && a < minInt64-b {
		return 0, false
	}
	return a + b, true
}

func safeSub(a, b int64) (int64, bool) {
	if b > 0 && a < minInt64+b {
		return 0, false
	}
	if b < 0 && a > maxInt64+b {
		return 0, false
	}
	return a - b, true
}

func safeMul(a, b int64) (int64, bool) {
	if a == 0 || b == 0 {
		return 0, true
	}
	if a == -1 && b == minInt64 {
		return 0, false
	}
	if b == -1 && a == minInt64 {
		return 0, false
	}
	if a > 0 {
		if b > 0 && a > maxInt64/b {
			return 0, false
		}
		if b < 0 && b < minInt64/a {
			return 0, false
		}
	} else {
		if b > 0 && a < minInt64/b {
			return 0, false
		}
		if b < 0 && a != 0 && -a > maxInt64/(-b) {
			return 0, false
		}
	}
	return a * b, true
}

// ---------- безопасный atoi ----------

func AtoiSafe(s string) (int64, bool) {
	if len(s) == 0 {
		return 0, false
	}
	sign := int64(1)
	i := 0
	if s[0] == '-' {
		sign = -1
		i++
	} else if s[0] == '+' {
		i++
	}
	if i >= len(s) {
		return 0, false
	}

	var n int64
	for ; i < len(s); i++ {
		c := s[i]
		if c < '0' || c > '9' {
			return 0, false
		}
		d := int64(c - '0')
		if sign == 1 {
			if n > (maxInt64-d)/10 {
				return 0, false
			}
			n = n*10 + d
		} else {
			if -n < (minInt64+d)/10 {
				return 0, false
			}
			n = n*10 + d
		}
	}
	return n * sign, true
}

// ---------- вывод ----------

func PrintStr(s string) {
	for _, r := range s {
		PrintRune(r)
	}
}

func PrintNbr(n int64) {
	if n < 0 {
		PrintRune('-')
		n = -n
	}
	if n >= 10 {
		PrintNbr(n / 10)
	}
	PrintRune(rune(n%10 + '0'))
}

func PrintRune(r rune) {
	os.Stdout.Write([]byte(string(r)))
}
