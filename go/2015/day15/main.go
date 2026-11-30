package main

import (
	"aoc/util"
	"fmt"
)

func part1(lines []string) int {
	return 0
}

func part2(lines []string) int {
	return 0
}

func main() {
	lines, err := util.ReadMultiLinesFile()
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("part 1:", part1(lines))
	fmt.Println("part 2:", part2(lines))
}
