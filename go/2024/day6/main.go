package main

import (
	"aoc/util"
	"fmt"
)

type Position struct {
	row, col, dir int
}

// Direction map
var directionMap = map[rune]int{
	'^': 0, '>': 1, 'v': 2, '<': 3,
}

// Directions for movement: up, right, down, left
var directions = []Position{
	{-1, 0, 0}, {0, 1, 0}, {1, 0, 0}, {0, -1, 0},
}

// Find the guard's starting position and direction
func findGuardStartAndDirection(grid []string) (int, int, int) {
	for r := 0; r < len(grid); r++ {
		for c := 0; c < len(grid[r]); c++ {
			if dir, exists := directionMap[rune(grid[r][c])]; exists {
				return r, c, dir
			}
		}
	}
	return -1, -1, -1
}

// Simulate the guard's movement for Part 1
func simulateGuardPart1(grid []string) int {
	rows := len(grid)
	cols := len(grid[0])
	startR, startC, dirIdx := findGuardStartAndDirection(grid)

	visited := make(map[Position]bool)
	visited[Position{startR, startC, 0}] = true
	currentR, currentC := startR, startC

	for {
		dr, dc := directions[dirIdx].row, directions[dirIdx].col
		frontR, frontC := currentR+dr, currentC+dc

		// Check if guard moves off the map
		if frontR < 0 || frontR >= rows || frontC < 0 || frontC >= cols {
			break
		}

		// Check obstacle
		if grid[frontR][frontC] == '#' {
			// Turn right
			dirIdx = (dirIdx + 1) % 4
			continue
		}

		// Move forward
		currentR, currentC = frontR, frontC
		visited[Position{currentR, currentC, 0}] = true
	}

	return len(visited)
}

// Simulate with loop detection for Part 2
func simulateWithLoopDetection(grid []string) (bool, int) {
	rows := len(grid)
	cols := len(grid[0])
	startR, startC, dirIdx := findGuardStartAndDirection(grid)

	visitedPositions := make(map[Position]bool)
	visitedPositions[Position{startR, startC, 0}] = true

	visitedStates := make(map[Position]bool)
	currentR, currentC := startR, startC

	for {
		state := Position{currentR, currentC, dirIdx}
		if visitedStates[state] {
			// Loop detected
			return true, len(visitedPositions)
		}
		visitedStates[state] = true

		dr, dc := directions[dirIdx].row, directions[dirIdx].col
		frontR, frontC := currentR+dr, currentC+dc

		// Check if guard moves off the map
		if frontR < 0 || frontR >= rows || frontC < 0 || frontC >= cols {
			return false, len(visitedPositions)
		}

		// Check obstacle
		if grid[frontR][frontC] == '#' {
			// Turn right
			dirIdx = (dirIdx + 1) % 4
			continue
		}

		// Move forward
		currentR, currentC = frontR, frontC
		visitedPositions[Position{currentR, currentC, 0}] = true
	}
}

// Count positions that can cause loops (Part 2)
func countLoopPositions(grid []string) int {
	rows := len(grid)
	cols := len(grid[0])
	startR, startC, _ := findGuardStartAndDirection(grid)

	loopCount := 0
	gridList := make([][]rune, rows)
	for i := range grid {
		gridList[i] = []rune(grid[i])
	}

	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			// Cannot place obstruction at guard's start
			if r == startR && c == startC {
				continue
			}
			if gridList[r][c] == '.' {
				// Temporarily place an obstruction
				original := gridList[r][c]
				gridList[r][c] = '#'

				modifiedGrid := make([]string, rows)
				for i := range gridList {
					modifiedGrid[i] = string(gridList[i])
				}

				loopDetected, _ := simulateWithLoopDetection(modifiedGrid)
				if loopDetected {
					loopCount++
				}

				// Restore the original state
				gridList[r][c] = original
			}
		}
	}

	return loopCount
}

func main() {
	// Example usage
	input, _ := util.ReadMultiLinesFile()
	// exampleMap := []string{
	// 	"....#.....",
	// 	".........#",
	// 	"..........",
	// 	"..#.......",
	// 	".......#..",
	// 	"..........",
	// 	".#..^.....",
	// 	"........#.",
	// 	"#.........",
	// 	"......#...",
	// }

	fmt.Println("Part 1 Result:", simulateGuardPart1(input))
	fmt.Println("Part 2 Result:", countLoopPositions(input))
}
