package main

import (
	"fmt"
	"strconv"
)

// splitNumber splits a number into two halves, returning them as integers.
func splitNumber(num int) (int, int) {
	numStr := strconv.Itoa(num)
	mid := len(numStr) / 2
	left, _ := strconv.Atoi(numStr[:mid])
	right, _ := strconv.Atoi(numStr[mid:])
	return left, right
}

// simulateBlinkCount calculates the total number of stones after a given number of iterations.
func simulateBlinkCount(stones []int, iterations int) int {
	cache := make(map[int]int) // Memoization cache for stone transformations

	var count func(int, int) int
	count = func(stone int, remainingBlinks int) int {
		if remainingBlinks == 0 {
			return 1 // Each stone contributes one to the total at the end of iterations
		}

		cacheKey := stone*1000 + remainingBlinks // Unique key for memoization
		if val, exists := cache[cacheKey]; exists {
			return val
		}

		switch {
		case stone == 0:
			// Rule 1: 0 becomes 1
			cache[cacheKey] = count(1, remainingBlinks-1)
		case len(strconv.Itoa(stone))%2 == 0:
			// Rule 2: Split into two stones
			left, right := splitNumber(stone)
			cache[cacheKey] = count(left, remainingBlinks-1) + count(right, remainingBlinks-1)
		default:
			// Rule 3: Multiply by 2024
			cache[cacheKey] = count(stone*2024, remainingBlinks-1)
		}

		return cache[cacheKey]
	}

	totalStones := 0
	for _, stone := range stones {
		totalStones += count(stone, iterations)
	}
	return totalStones
}

func main() {
	// Initial arrangement of stones
	// stones := []int{125, 17}
	stones := []int{0, 27, 5409930, 828979, 4471, 3, 68524, 170}
	iterations := 75

	// Calculate total number of stones after 75 blinks
	totalStones := simulateBlinkCount(stones, iterations)
	fmt.Printf("Total number of stones after %d blinks: %d\n", iterations, totalStones)
}
