package main

import (
	"aoc/util"
)

// type Position struct {
// 	X, Y int
// }

// // Direction vectors for up, right, down, left
// var directions = []Position{
// 	{-1, 0}, // up
// 	{0, 1},  // right
// 	{1, 0},  // down
// 	{0, -1}, // left
// }

// // Turn right: increment direction index mod 4
// func turnRight(dir int) int {
// 	return (dir + 1) % 4
// }

// func simulateGuard(grid [][]rune) int {
// 	rows := len(grid)
// 	cols := len(grid[0])
// 	var guardPos Position
// 	var direction int

// 	// Find initial guard position and direction
// 	for i := 0; i < rows; i++ {
// 		for j := 0; j < cols; j++ {
// 			if grid[i][j] == '^' || grid[i][j] == '>' || grid[i][j] == 'v' || grid[i][j] == '<' {
// 				guardPos = Position{i, j}
// 				switch grid[i][j] {
// 				case '^':
// 					direction = 0
// 				case '>':
// 					direction = 1
// 				case 'v':
// 					direction = 2
// 				case '<':
// 					direction = 3
// 				}
// 				grid[i][j] = '.' // Clear initial position
// 			}
// 		}
// 	}

// 	visited := make(map[Position]bool)
// 	visited[guardPos] = true

// 	for {
// 		// Calculate next position
// 		nextPos := Position{
// 			X: guardPos.X + directions[direction].X,
// 			Y: guardPos.Y + directions[direction].Y,
// 		}

// 		// Check if out of bounds
// 		if nextPos.X < 0 || nextPos.Y < 0 || nextPos.X >= rows || nextPos.Y >= cols {
// 			break
// 		}

// 		// Check if next position is an obstacle
// 		if grid[nextPos.X][nextPos.Y] == '#' {
// 			direction = turnRight(direction)
// 		} else {
// 			// Move to the next position
// 			guardPos = nextPos
// 			visited[guardPos] = true
// 		}
// 	}

// 	return len(visited)
// }

func solvePart1() {
	input, _ := util.ReadMultiLinesFile()
	// Input map
	// input := []string{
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

	// Convert input to a grid
	grid := make([][]rune, len(input))
	for i, line := range input {
		grid[i] = []rune(line)
	}

	// Simulate and get result
	// result := simulateGuard(grid)
	// fmt.Println("Distinct positions visited:", result)
}
