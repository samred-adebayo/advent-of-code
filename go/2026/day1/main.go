package main

import (
	"aoc/util"
	"cmp"
	"fmt"
	"maps"
	"slices"
)

func multiply(nums []int) int {
	product := 1
	for _, num := range nums {
		product *= num
	}

	return product
}

func part1(keys []int) int {
	top3 := keys[:min(3, len(keys))]
	fmt.Println("Top 3 IDs:", top3)

	return multiply(top3)
}

func part2(keys []int) int {
	bottom3 := keys[max(0, len(keys)-3):]
	fmt.Println("Bottom 3 IDs:", bottom3)

	return multiply(bottom3)
}

func main() {
	lines, err := util.ReadMultiLinesIntFile()
	if err != nil {
		fmt.Println(err)
		return
	}

	countMap := map[int]int{}
	for _, ID := range lines {
		countMap[ID]++
	}

	keys := slices.Collect(maps.Keys(countMap))
	slices.SortFunc(keys, func(a, b int) int {
		return cmp.Compare(countMap[b], countMap[a]) // Sort descending by count
	})

	fmt.Println("part 1:", part1(keys))
	fmt.Println("part 2:", part2(keys))
}
