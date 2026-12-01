package main

import (
	"aoc/util"
	"cmp"
	"fmt"
	"maps"
	"slices"
)

func part1(lines []int) int {
	countMap := map[int]int{}

	for _, ID := range lines {
		countMap[ID]++
	}

	keys := slices.Collect(maps.Keys(countMap))
	slices.SortFunc(keys, func(a, b int) int {
		return cmp.Compare(countMap[b], countMap[a]) // Sort descending by count
	})

	top3 := keys[:min(3, len(keys))]
	fmt.Println("Top 3 IDs:", top3)

	// multiple the top 3 keys
	product := 1
	for _, key := range keys[:min(3, len(keys))] {
		product *= key
	}

	return product
}

func part2(lines []int) int {
	countMap := map[int]int{}

	for _, ID := range lines {
		countMap[ID]++
	}

	keys := slices.Collect(maps.Keys(countMap))
	slices.SortFunc(keys, func(a, b int) int {
		return cmp.Compare(countMap[a], countMap[b]) // Sort ascending by count
	})

	top3 := keys[:min(3, len(keys))]
	fmt.Println("Bottom 3 IDs:", top3)

	// multiple the top 3 keys
	product := 1
	for _, key := range keys[:min(3, len(keys))] {
		product *= key
	}

	return product
}

func main() {
	lines, err := util.ReadMultiLinesIntFile()
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("part 1:", part1(lines))
	fmt.Println("part 2:", part2(lines))
}
