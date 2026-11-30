package main

import (
	"aoc/util"
	"fmt"
	"strconv"
	"strings"
)

// Parse the input into rules and updates
func parseInput(input string) ([][2]int, [][]int) {
	parts := strings.Split(input, "\n\n")
	rules := strings.Split(parts[0], "\n")
	updates := strings.Split(parts[1], "\n")

	fmt.Println(rules, "rules")
	fmt.Println(updates, "updates")
	var orderingRules [][2]int
	for _, rule := range rules {
		if rule == "" {
			continue
		}
		pages := strings.Split(rule, "|")
		x, _ := strconv.Atoi(pages[0])
		y, _ := strconv.Atoi(pages[1])
		orderingRules = append(orderingRules, [2]int{x, y})
	}

	var updateLists [][]int
	for _, update := range updates {
		if update == "" {
			continue
		}
		pages := strings.Split(update, ",")
		var updateList []int
		for _, page := range pages {
			pageNum, _ := strconv.Atoi(page)
			updateList = append(updateList, pageNum)
		}
		updateLists = append(updateLists, updateList)
	}

	return orderingRules, updateLists
}

// Check if a single update is in the correct order
func isCorrectOrder(update []int, rules [][2]int) bool {
	pagePosition := make(map[int]int)
	for i, page := range update {
		pagePosition[page] = i
	}

	for _, rule := range rules {
		x, y := rule[0], rule[1]
		// Ignore rules with pages not in the update
		posX, okX := pagePosition[x]
		posY, okY := pagePosition[y]
		if okX && okY && posX > posY {
			return false
		}
	}
	return true
}

// Topological sort to reorder pages according to rules
func reorderPages(update []int, rules [][2]int) []int {
	// Build graph and in-degree count for topological sorting
	graph := make(map[int][]int)
	inDegree := make(map[int]int)

	// Initialize graph and in-degrees for pages in the update
	for _, page := range update {
		graph[page] = []int{}
		inDegree[page] = 0
	}

	// Add edges based on rules and update in-degrees
	for _, rule := range rules {
		x, y := rule[0], rule[1]
		// if _, okX := graph[x]; okX && _, okY := graph[y]; okY {
		_, okX := graph[x]
		_, okY := graph[y]
		if okX && okY {
			graph[x] = append(graph[x], y)
			inDegree[y]++
		}
	}

	// Perform topological sort (Kahn's algorithm)
	var queue []int
	for node, degree := range inDegree {
		if degree == 0 {
			queue = append(queue, node)
		}
	}

	var sorted []int
	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]
		sorted = append(sorted, node)
		for _, neighbor := range graph[node] {
			inDegree[neighbor]--
			if inDegree[neighbor] == 0 {
				queue = append(queue, neighbor)
			}
		}
	}

	return sorted
}

// Get the middle element of a slice
func getMiddleElement(slice []int) int {
	n := len(slice)
	return slice[n/2]
}

func main() {
	input, _ := util.ReadMultiLinesFile()
	rulesCount := 0
	updateCount := 0
	for _, inputLine := range input {
		if len(inputLine) == 0 {
			break
		}
		if strings.Contains(inputLine, "|") {
			rulesCount++
		}
		if strings.Contains(inputLine, ",") {
			updateCount++
		}
	}

	fmt.Println(rulesCount, updateCount)
	// rules := make([]string, 0)
	// updates := make([]string, 0)
	// orderingRules, updates := parseInput(input)

	// var fixedMiddleSum int
	// for _, update := range updates {
	// 	if !isCorrectOrder(update, orderingRules) {
	// 		// Reorder incorrectly ordered update
	// 		correctedUpdate := reorderPages(update, orderingRules)
	// 		middle := getMiddleElement(correctedUpdate)
	// 		fixedMiddleSum += middle
	// 	}
	// }

	solvePart1()
	// fmt.Println("Sum of middle elements of fixed updates:", fixedMiddleSum)
}
