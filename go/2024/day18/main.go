package main

import (
	"aoc/util"
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

const gridSize = 71
const inf = math.MaxInt64

// Directions for movement: up, right, down, left
var directions = [4][2]int{
	{-1, 0}, // Up
	{0, 1},  // Right
	{1, 0},  // Down
	{0, -1}, // Left
}

// BFS function to find shortest path from src to destination
func bfs(src, dest [2]int, grid [][]rune) int {
	queue := [][2]int{src}
	dist := make([][]int, gridSize)
	for i := range dist {
		dist[i] = make([]int, gridSize)
		for j := range dist[i] {
			dist[i][j] = inf
		}
	}
	dist[src[0]][src[1]] = 0

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]
		x, y := curr[0], curr[1]

		for _, d := range directions {
			ni, nj := x+d[0], y+d[1]
			if ni >= 0 && ni < gridSize && nj >= 0 && nj < gridSize && grid[ni][nj] == '.' && dist[ni][nj] == inf {
				dist[ni][nj] = dist[x][y] + 1
				queue = append(queue, [2]int{ni, nj})
			}
		}
	}

	if dist[dest[0]][dest[1]] == inf {
		return -1
	}
	return dist[dest[0]][dest[1]]
}

func main() {
	filepath, _ := util.InputPath()
	file, err := os.Open(filepath)
	if err != nil {
		fmt.Println("error opening file")
		return
	}

	// Read input
	scanner := bufio.NewScanner(file)
	var bad [][]int
	for scanner.Scan() {
		line := scanner.Text()
		coords := strings.Split(line, ",")
		x, _ := strconv.Atoi(coords[0])
		y, _ := strconv.Atoi(coords[1])
		bad = append(bad, []int{x, y})
	}

	// Part 1: Grid initialization and BFS with first 1024 corrupted positions
	grid := make([][]rune, gridSize)
	for i := range grid {
		grid[i] = make([]rune, gridSize)
		for j := range grid[i] {
			grid[i][j] = '.'
		}
	}

	// Mark the first 1024 corrupted positions
	for i := 0; i < 1024; i++ {
		x, y := bad[i][0], bad[i][1]
		grid[x][y] = '#'
	}

	// Perform BFS to find the shortest path from (0,0) to (70,70)
	result := bfs([2]int{0, 0}, [2]int{gridSize - 1, gridSize - 1}, grid)
	fmt.Println("Part 1:", result)

	// Part 2: Binary search for the earliest corrupted position that can still allow a path
	low, high := 0, len(bad)-1
	var finalCoord [2]int

	for low <= high {
		mid := low + (high-low)/2

		// Reset the grid
		for i := range grid {
			for j := range grid[i] {
				grid[i][j] = '.'
			}
		}

		// Mark the first 'mid' corrupted positions
		for i := 0; i <= mid; i++ {
			x, y := bad[i][0], bad[i][1]
			grid[x][y] = '#'
		}

		// Perform BFS again with the new corrupted positions
		dist := bfs([2]int{0, 0}, [2]int{gridSize - 1, gridSize - 1}, grid)

		if dist == -1 {
			// No valid path found, so binary search needs to explore earlier corrupted points
			finalCoord = [2]int{bad[mid][0], bad[mid][1]}
			high = mid - 1
		} else {
			// A valid path was found, try searching later corrupted positions
			low = mid + 1
		}
	}

	// Output the final coordinate
	fmt.Println("Part 2:", finalCoord[0], finalCoord[1])
}

// type Point struct {
// 	x, y int
// }

// func parseInput(filename string) ([]Point, error) {
// 	data, err := ioutil.ReadFile(filename)
// 	if err != nil {
// 		return nil, err
// 	}
// 	lines := strings.Split(string(data), "\n")
// 	var coordinates []Point

// 	for _, line := range lines {
// 		if line != "" {
// 			parts := strings.Split(line, ",")
// 			x, err := strconv.Atoi(parts[0])
// 			if err != nil {
// 				return nil, err
// 			}
// 			y, err := strconv.Atoi(parts[1])
// 			if err != nil {
// 				return nil, err
// 			}
// 			coordinates = append(coordinates, Point{x, y})
// 		}
// 	}
// 	return coordinates, nil
// }
