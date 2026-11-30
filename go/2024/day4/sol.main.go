// // package main

// // import (
// // 	"fmt"
// // )

// // // var directions = [8][2]int{
// // // 	{0, 1},   // Right
// // // 	{0, -1},  // Left
// // // 	{1, 0},   // Down
// // // 	{-1, 0},  // Up
// // // 	{1, 1},   // Down-Right
// // // 	{-1, -1}, // Up-Left
// // // 	{1, -1},  // Down-Left
// // // 	{-1, 1},  // Up-Right
// // // }

// // // func isValid(grid [][]rune, x, y int) bool {
// // // 	return x >= 0 && x < len(grid) && y >= 0 && y < len(grid[0])
// // // }

// // // // part 1
// // // func countWord(grid [][]rune, word string) int {
// // // 	count := 0
// // // 	wordLen := len(word)
// // // 	wordRunes := []rune(word)

// // // 	for i := 0; i < len(grid); i++ {
// // // 		for j := 0; j < len(grid[0]); j++ {
// // // 			for _, dir := range directions {
// // // 				x, y := i, j
// // // 				found := true

// // // 				for k := 0; k < wordLen; k++ {
// // // 					if !isValid(grid, x, y) || grid[x][y] != wordRunes[k] {
// // // 						found = false
// // // 						break
// // // 					}
// // // 					x += dir[0]
// // // 					y += dir[1]
// // // 				}

// // // 				if found {
// // // 					count++
// // // 				}
// // // 			}
// // // 		}
// // // 	}
// // // 	return count
// // // }

// // // part 2
// // func isValid(grid [][]rune, x, y int) bool {
// // 	return x >= 0 && x < len(grid) && y >= 0 && y < len(grid[0])
// // }

// // // func countXMAS(grid [][]rune) int {
// // // 	count := 0

// // //		// Iterate through the grid
// // //		for i := 0; i < len(grid); i++ {
// // //			for j := 0; j < len(grid[0]); j++ {
// // //				// Look for the central 'A' of the X-MAS
// // //				if grid[i][j] == 'A' {
// // //					// Check the 4 diagonal combinations
// // //					// Top-left to bottom-right (MAS forwards)
// // //					if isValid(grid, i-1, j-1) && isValid(grid, i+1, j+1) &&
// // //						grid[i-1][j-1] == 'M' && grid[i-1][j+1] == 'S' &&
// // //						grid[i+1][j-1] == 'M' && grid[i+1][j+1] == 'S' {
// // //						count++
// // //					}
// // //					// Top-right to bottom-left (MAS forwards)
// // //					if isValid(grid, i-1, j+1) && isValid(grid, i+1, j-1) &&
// // //						grid[i-1][j+1] == 'M' && grid[i-1][j-1] == 'S' &&
// // //						grid[i+1][j+1] == 'M' && grid[i+1][j-1] == 'S' {
// // //						count++
// // //					}
// // //					// Top-left to bottom-right (MAS backwards)
// // //					if isValid(grid, i-1, j-1) && isValid(grid, i+1, j+1) &&
// // //						grid[i-1][j+1] == 'M' && grid[i-1][j-1] == 'S' &&
// // //						grid[i+1][j+1] == 'M' && grid[i+1][j-1] == 'S' {
// // //						count++
// // //					}
// // //					// Top-right to bottom-left (MAS backwards)
// // //					if isValid(grid, i-1, j+1) && isValid(grid, i+1, j-1) &&
// // //						grid[i-1][j-1] == 'M' && grid[i-1][j+1] == 'S' &&
// // //						grid[i+1][j-1] == 'M' && grid[i+1][j+1] == 'S' {
// // //						count++
// // //					}
// // //				}
// // //			}
// // //		}
// // //		return count
// // //	}
// // func countXMAS(grid [][]rune) int {
// // 	count := 0

// // 	// Iterate through the grid
// // 	for i := 0; i < len(grid); i++ {
// // 		for j := 0; j < len(grid[0]); j++ {
// // 			// Look for the central 'A' of the X-MAS
// // 			if grid[i][j] == 'A' {
// // 				// Check for X-MAS pattern
// // 				if isValid(grid, i-1, j-1) && isValid(grid, i-1, j+1) &&
// // 					isValid(grid, i+1, j-1) && isValid(grid, i+1, j+1) &&
// // 					grid[i-1][j-1] == 'M' && grid[i-1][j+1] == 'S' &&
// // 					grid[i+1][j-1] == 'S' && grid[i+1][j+1] == 'M' {
// // 					count++
// // 				}
// // 				// Check for inverted X-MAS pattern
// // 				if isValid(grid, i-1, j+1) && isValid(grid, i-1, j-1) &&
// // 					isValid(grid, i+1, j+1) && isValid(grid, i+1, j-1) &&
// // 					grid[i-1][j+1] == 'M' && grid[i-1][j-1] == 'S' &&
// // 					grid[i+1][j+1] == 'S' && grid[i+1][j-1] == 'M' {
// // 					count++
// // 				}
// // 			}
// // 		}
// // 	}
// // 	return count
// // }

// // func main() {
// // 	// grid, _ := util.ReadMultiLinesFile()
// // 	grid := []string{
// // 		// "M.S",
// // 		// ".A.",
// // 		// "M.S",
// // 		".M.S......",
// // 		"..A..MSMS.",
// // 		".M.S.MAA..",
// // 		"..A.ASMSM.",
// // 		".M.S.M....",
// // 		"..........",
// // 		"S.S.S.S.S.",
// // 		".A.A.A.A..",
// // 		"M.M.M.M.M.",
// // 		"..........",
// // 	}

// // 	// Convert to a 2D rune slice
// // 	runeGrid := make([][]rune, len(grid))
// // 	for i := range grid {
// // 		runeGrid[i] = []rune(grid[i])
// // 	}

// // 	// word := "XMAS"
// // 	// result := countWord(runeGrid, word)
// // 	// fmt.Printf("The word '%s' appears %d times in the grid.\n", word, result)
// // 	fmt.Printf("The word '%s' appears %d times in the grid.\n", "X-MAS", countXMAS(runeGrid))

// // }

// package main

// import (
// 	"fmt"
// )

// func isValid(grid [][]rune, x, y int) bool {
// 	return x >= 0 && x < len(grid) && y >= 0 && y < len(grid[0])
// }

// // func countXMAS(grid [][]rune) int {
// // 	count := 0

// // 	// Iterate through the grid
// // 	for i := 0; i < len(grid); i++ {
// // 		for j := 0; j < len(grid[0]); j++ {
// // 			// Look for the central 'A' of the X-MAS
// // 			if grid[i][j] == 'A' {
// // 				// Check for X-MAS pattern
// // 				if isValid(grid, i-1, j-1) && isValid(grid, i-1, j+1) &&
// // 					isValid(grid, i+1, j-1) && isValid(grid, i+1, j+1) &&
// // 					grid[i-1][j-1] == 'M' && grid[i-1][j+1] == 'S' &&
// // 					grid[i+1][j-1] == 'S' && grid[i+1][j+1] == 'M' {
// // 					count++
// // 				}
// // 				// Check for inverted X-MAS pattern
// // 				if isValid(grid, i-1, j+1) && isValid(grid, i-1, j-1) &&
// // 					isValid(grid, i+1, j+1) && isValid(grid, i+1, j-1) &&
// // 					grid[i-1][j+1] == 'M' && grid[i-1][j-1] == 'S' &&
// // 					grid[i+1][j+1] == 'S' && grid[i+1][j-1] == 'M' {
// // 					count++
// // 				}
// // 			}
// // 		}
// // 	}
// // 	return count
// // }

// // func countXMAS(grid [][]rune) int {
// // 	count := 0
// // 	for i := 0; i < len(grid); i++ {
// // 		for j := 0; j < len(grid[0]); j++ {
// // 			if grid[i][j] == 'M' {
// // 				// Check top-left to bottom-right diagonal
// // 				if i+2 < len(grid) && j+2 < len(grid[0]) &&
// // 					grid[i+1][j+1] == 'A' && (grid[i+2][j+2] == 'S' || grid[i+2][j+2] == 'M') {
// // 					count++
// // 				}
// // 				// Check top-right to bottom-left diagonal
// // 				if i-2 >= 0 && j+2 < len(grid[0]) &&
// // 					grid[i-1][j+1] == 'A' && (grid[i-2][j+2] == 'S' || grid[i-2][j+2] == 'M') {
// // 					count++
// // 				}
// // 			}
// // 		}
// // 	}
// // 	return count
// // }

// func countXMAS(grid [][]rune) int {
// 	count := 0
// 	visited := make(map[int]map[int]bool)
// 	// visited = map[int]map[int]bool{
// 	// 	3: {4: false},
// 	// }
// 	for i := 0; i < len(grid); i++ {
// 		if visited[i] == nil {
// 			visited[i] = make(map[int]bool)
// 		}
// 		for j := 0; j < len(grid[0]); j++ {
// 			firstMap, _ := visited[i]
// 			secondMap, _ := firstMap[j]
// 			// firstMap, firstMapOk := visited[i]
// 			// secondMap, secondMapOk := firstMap[j]
// 			// if grid[i][j] == 'M' && !visited[i][j] {
// 			if grid[i][j] == 'M' && !secondMap {
// 				// Check top-left to bottom-right diagonal
// 				if i+2 < len(grid) && j+2 < len(grid[0]) && grid[i+1][j+1] == 'A' && (grid[i+2][j+2] == 'S' || grid[i+2][j+2] == 'M') {
// 					count++
// 					// visited[i+2][j+2] = true
// 					updateKey := j + 2
// 					update := map[int]bool{
// 						updateKey: true,
// 					}
// 					visited[i+2] = update
// 				}
// 				// Check top-right to bottom-left diagonal
// 				if i-2 >= 0 && j+2 < len(grid[0]) && grid[i-1][j+1] == 'A' && (grid[i-2][j+2] == 'S' || grid[i-2][j+2] == 'M') {
// 					count++
// 					// visited[i-2][j+2] = true
// 					updateKey := j + 2
// 					update := map[int]bool{
// 						updateKey: true,
// 					}
// 					visited[i+2] = update
// 				}
// 			}
// 		}
// 	}
// 	return count
// }

// // func countXMAS(grid [][]rune) int {
// // 	count := 0
// // 	visited := make(map[int]map[int]bool)

// // 	for i := 0; i < len(grid); i++ {
// // 		for j := 0; j < len(grid[0]); j++ {
// // 			if grid[i][j] == 'M' {
// // 				// Ensure the inner map exists for the current row
// // 				if visited[i] == nil {
// // 					visited[i] = make(map[int]bool)
// // 				}

// // 				if !visited[i][j] {
// // 					// Check top-left to bottom-right diagonal
// // 					if i+2 < len(grid) && j+2 < len(grid[0]) &&
// // 						grid[i+1][j+1] == 'A' && (grid[i+2][j+2] == 'S' || grid[i+2][j+2] == 'M') {
// // 						count++
// // 						visited[i+2][j+2] = true
// // 					}
// // 					// Check top-right to bottom-left diagonal
// // 					if i-2 >= 0 && j+2 < len(grid[0]) &&
// // 						grid[i-1][j+1] == 'A' && (grid[i-2][j+2] == 'S' || grid[i-2][j+2] == 'M') {
// // 						count++
// // 						visited[i-2][j+2] = true
// // 					}
// // 				}
// // 			}
// // 		}
// // 	}
// // 	return count
// // }

// func main() {
// 	// Test case 1
// 	grid1 := []string{
// 		"M.S",
// 		".A.",
// 		"M.S",
// 	}

// 	// Convert to a 2D rune slice
// 	runeGrid1 := make([][]rune, len(grid1))
// 	for i := range grid1 {
// 		runeGrid1[i] = []rune(grid1[i])
// 	}

// 	fmt.Printf("Test Case 1: %d\n", countXMAS(runeGrid1)) // Expected: 1

// 	// Test case 2
// 	// grid2, _ := util.ReadMultiLinesFile()
// 	grid2 := []string{
// 		".M.S......",
// 		"..A..MSMS.",
// 		".M.S.MAA..",
// 		"..A.ASMSM.",
// 		".M.S.M....",
// 		"..........",
// 		"S.S.S.S.S.",
// 		".A.A.A.A..",
// 		"M.M.M.M.M.",
// 		"..........",
// 	}

// 	// Convert to a 2D rune slice
// 	runeGrid2 := make([][]rune, len(grid2))
// 	for i := range grid2 {
// 		runeGrid2[i] = []rune(grid2[i])
// 	}

// 	fmt.Printf("Test Case 2: %d\n", countXMAS(runeGrid2)) // Expected: 9
// }

package main

import (
	"aoc/util"
	"fmt"
)

func sol() {
	input, _ := util.ReadMultiLinesFile()

	fmt.Println("answer for part 1: ", countXMAS(input))
	fmt.Println("answer for part 2: ", countXMAS2(input))
}

func countXMAS(input []string) int {
	count := 0
	for i := 0; i < len(input); i++ {
		for j, char := range input[i] {
			if char == 'X' {
				count += checkIndex(input, i, j)
			}
		}
	}
	return count
}

func checkIndex(input []string, i, j int) int {
	count := 0

	// horizontal backwards
	if j >= 3 {
		if input[i][j] == byte('X') && input[i][j-1] == byte('M') && input[i][j-2] == byte('A') && input[i][j-3] == byte('S') {
			count++
		}
	}

	// horizontal forward
	if j <= (len(input[0]) - 1 - 3) {
		if input[i][j] == byte('X') && input[i][j+1] == byte('M') && input[i][j+2] == byte('A') && input[i][j+3] == byte('S') {
			count++
		}
	}

	// vertical upwards
	if i >= 3 {
		if input[i][j] == byte('X') && input[i-1][j] == byte('M') && input[i-2][j] == byte('A') && input[i-3][j] == byte('S') {
			count++
		}
	}

	// vertical downwards
	if i <= (len(input[0]) - 1 - 3) {
		if input[i][j] == byte('X') && input[i+1][j] == byte('M') && input[i+2][j] == byte('A') && input[i+3][j] == byte('S') {
			count++
		}
	}

	// diagonal upwards right
	if i >= 3 && j <= (len(input[0])-1-3) {
		if input[i][j] == byte('X') && input[i-1][j+1] == byte('M') && input[i-2][j+2] == byte('A') && input[i-3][j+3] == byte('S') {
			count++
		}
	}

	// diagonal upwards left
	if i >= 3 && j >= 3 {
		if input[i][j] == byte('X') && input[i-1][j-1] == byte('M') && input[i-2][j-2] == byte('A') && input[i-3][j-3] == byte('S') {
			count++
		}
	}

	// diagonal downwards right
	if i <= (len(input[0])-1-3) && j <= (len(input[0])-1-3) {
		if input[i][j] == byte('X') && input[i+1][j+1] == byte('M') && input[i+2][j+2] == byte('A') && input[i+3][j+3] == byte('S') {
			count++
		}
	}

	// diagonal downwards left
	if i <= (len(input[0])-1-3) && j >= 3 {
		if input[i][j] == byte('X') && input[i+1][j-1] == byte('M') && input[i+2][j-2] == byte('A') && input[i+3][j-3] == byte('S') {
			count++
		}
	}

	return count
}

func countXMAS2(input []string) int {
	count := 0
	for i := 1; i < len(input)-1; i++ {
		for j, char := range input[i] {
			if char == 'A' {
				count += checkIndex2(input, i, j)
			}
		}
	}
	return count
}

func checkIndex2(input []string, i, j int) int {
	count := 0

	if j < 1 || j > len(input[i])-2 {
		return 0
	}

	// M.M
	// .A.
	// S.S
	if input[i-1][j+1] == byte('M') && input[i-1][j-1] == byte('M') && input[i+1][j-1] == byte('S') && input[i+1][j+1] == byte('S') {
		count++
	}

	// S.S
	// .A.
	// M.M
	if input[i-1][j+1] == byte('S') && input[i-1][j-1] == byte('S') && input[i+1][j-1] == byte('M') && input[i+1][j+1] == byte('M') {
		count++
	}

	// M.S
	// .A.
	// M.S
	if input[i-1][j+1] == byte('S') && input[i-1][j-1] == byte('M') && input[i+1][j-1] == byte('M') && input[i+1][j+1] == byte('S') {
		count++
	}

	// S.M
	// .A.
	// S.M
	if input[i-1][j+1] == byte('M') && input[i-1][j-1] == byte('S') && input[i+1][j-1] == byte('S') && input[i+1][j+1] == byte('M') {
		count++
	}
	return count
}
