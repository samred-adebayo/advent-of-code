package main

import (
	"aoc/util"
	"fmt"
	"strings"
)

func part1(program string) int {
	pattern := "roygbv"
	currentStoneIndex := 0
	stepsTotal := 0

	// loop through the program
	for _, nextStoneRune := range program {
		nextStoneIndex := strings.IndexRune(pattern, nextStoneRune)

		stepsDiff := nextStoneIndex - currentStoneIndex
		if stepsDiff < 1 {
			stepsDiff = len(pattern) + stepsDiff
		}

		stepsTotal = stepsTotal + stepsDiff
		currentStoneIndex = nextStoneIndex
	}
	return stepsTotal
}

func part2(program string) int {
	order := "rvbgyo" // backwards round the circle, starting at red

	counts := make(map[string]int)

	for _, char := range program {
		counts[string(char)]++
	}

	var rearranged strings.Builder
	for _, char := range order {
		letter := string(char)
		rearranged.WriteString(strings.Repeat(letter, counts[letter]))
	}

	return part1(rearranged.String())
}

func main() {
	lines, err := util.ReadOneLineFile()
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("part 1:", part1(lines))
	fmt.Println("part 2:", part2(lines))
}
