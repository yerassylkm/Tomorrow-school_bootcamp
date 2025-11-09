package main

import "github.com/01-edu/z01"

type point struct {
	x int
	y int
}

func setPoint(p *point) {
	p.x = 42
	p.y = 21
}

func main() {
	points := &point{}
	setPoint(points)

	output := []rune{120, 32, 61, 32, 52, 50, 44, 32, 121, 32, 61, 32, 50, 49}

	for _, r := range output {
		z01.PrintRune(r)
	}
	z01.PrintRune('\n')
}
