package main

import (
	"aoc/util"
	"fmt"
	"strings"
	// aoc "github.com/shraddhaag/aoc/library"
)

func main() {
	input, _ := util.ReadMultiLinesFile()
	ans1, ans2 := getTokenCount(getPrizes(input))
	fmt.Println("answer for part 2: ", ans1)
	fmt.Println("answer for part 2: ", ans2)
}

type p struct {
	x, y int
}

func getPrizes(input []string) [][]p {
	p1, p2, p3 := p{}, p{}, p{}
	prizes := [][]p{}
	for _, line := range input {
		switch {
		case strings.Index(line, "Button A") != -1:
			x, y := util.FetchNumFromStringIgnoringNonNumeric(line[strings.Index(line, "X"):strings.Index(line, "Y")]), util.FetchNumFromStringIgnoringNonNumeric(line[strings.Index(line, "Y"):])
			p1 = p{x, y}
		case strings.Index(line, "Button B") != -1:
			x, y := util.FetchNumFromStringIgnoringNonNumeric(line[strings.Index(line, "X"):strings.Index(line, "Y")]), util.FetchNumFromStringIgnoringNonNumeric(line[strings.Index(line, "Y"):])
			p2 = p{x, y}
		case strings.Index(line, "Prize") != -1:
			x, y := util.FetchNumFromStringIgnoringNonNumeric(line[strings.Index(line, "X"):strings.Index(line, "Y")]), util.FetchNumFromStringIgnoringNonNumeric(line[strings.Index(line, "Y"):])
			p3 = p{x, y}
			prizes = append(prizes, []p{p1, p2, p3})
		}
	}
	return prizes
}

func getIntersection(p1, p2, p3 p, add int) (bool, p) {
	// fmt.Println(x, y)
	p3.x += add
	p3.y += add
	if (((p2.x*(-p3.y))-(p2.y*(-p3.x)))%((p1.x*p2.y)-(p1.y*p2.x)) == 0) &&
		((((-p3.x)*p1.y)-((-p3.y)*p1.x))%((p1.x*p2.y)-(p1.y*p2.x)) == 0) {
		x := ((p2.x * (-p3.y)) - (p2.y * (-p3.x))) / ((p1.x * p2.y) - (p1.y * p2.x))
		y := (((-p3.x) * p1.y) - ((-p3.y) * p1.x)) / ((p1.x * p2.y) - (p1.y * p2.x))
		return true, p{x, y}
	}
	return false, p{}
}

func getTokenCount(input [][]p) (int, int) {
	count1, count2 := 0, 0
	for _, prize := range input {
		isValid1, tokens1 := getIntersection(prize[0], prize[1], prize[2], 0)
		if isValid1 {
			count1 += tokens1.x*3 + tokens1.y
		}

		isValid2, tokens2 := getIntersection(prize[0], prize[1], prize[2], 10000000000000)
		// fmt.Println(prize, isValid)
		if isValid2 {
			count2 += tokens2.x*3 + tokens2.y

		}
	}
	return count1, count2
}
