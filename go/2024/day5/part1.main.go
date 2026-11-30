package main

import (
	"aoc/util"
	"fmt"
	"strconv"
	"strings"
)

// Parse the input into rules and updates
func parseInputPart1(input string) ([][2]int, [][]int) {
	parts := strings.Split(input, "\n\n")
	rules := strings.Split(parts[0], "\n")
	updates := strings.Split(parts[1], "\n")

	fmt.Println(rules[0], "rules")
	fmt.Println(len(rules), "rules")
	// fmt.Println(updates, "updates")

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
func isCorrectOrderPart1(update []int, rules [][2]int) bool {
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

// Get the middle element of a slice
func getMiddleElementPart1(slice []int) int {
	n := len(slice)
	return slice[n/2]
}

func solvePart1() {

	input, err := util.ReadInput()
	if err != nil {
		fmt.Println(err)
		return
	}
	orderingRules, updates := parseInputPart1(input)

	var validMiddleSum int
	for _, update := range updates {
		if isCorrectOrderPart1(update, orderingRules) {
			middle := getMiddleElementPart1(update)
			validMiddleSum += middle
		}
	}

	fmt.Println("Sum of middle elements of valid updates:", validMiddleSum)
}
