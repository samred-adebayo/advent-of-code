package main

import (
	"aoc/util"
	"fmt"
	"strings"
)

// const sample = `MMMSXXMASM
// MSAMXMSMSA
// AMXSXMAAMM
// MSAMASMSMX
// XMASAMXAMM
// XXAMMXXAMA
// SMSMSASXSS
// SAXAMASAAA
// MAMMMXMMMM
// MXMXAXMASX`

func main() {
	// sampleInput := strings.Split(sample, "\n")
	input, _ := util.ReadMultiLinesFile()

	wordGrid := make([][]string, 0)
	for _, inputLine := range input {
		wordGrid = append(wordGrid, strings.Split(inputLine, ""))
	}

	fmt.Println(findXMAS(wordGrid))
}

func findXMAS(wordGrid [][]string) int {
	xmasCount := 0
	// range through each inputLine Set, aliased gridRow
	// gridRowIdx represents row position of item
	for gridRowIdx, gridRow := range wordGrid {
		// fmt.Println(gridRowIdx, gridRow)
		// range through the content of the input line, aliased gridRowItem
		// gridRowItemIdx represents column position of item
		for gridRowItemIdx, gridRowItem := range gridRow {
			if gridRowItem == "X" {
				xmasCount += findXMASMatch(wordGrid, gridRowIdx, gridRowItemIdx)
				// fmt.Printf("my position is on wordGrid[%v][%v]", gridRowIdx, gridRowItemIdx)
				// fmt.Println("----")
			}
		}
	}
	// defer fmt.Println("wordgrid len", len(wordGrid), len(wordGrid[0]))
	return xmasCount
}

// findXMASMatch if we can get a MAS connected to this X
func findXMASMatch(wordGrid [][]string, currRow, currColumn int) int {
	matchCount := 0
	canCheckUp := currRow-3 >= 0
	canCheckDown := currRow+3 < len(wordGrid)
	canCheckRight := currColumn+3 < len(wordGrid[currRow])
	canCheckLeft := currColumn-3 >= 0
	// ⬇️
	if canCheckDown {
		isM := wordGrid[currRow+1][currColumn] == "M"
		isA := wordGrid[currRow+2][currColumn] == "A"
		isS := wordGrid[currRow+3][currColumn] == "S"
		if isM && isA && isS {
			matchCount++
		}
	}

	// ⬆️
	if canCheckUp {
		isM := wordGrid[currRow-1][currColumn] == "M"
		isA := wordGrid[currRow-2][currColumn] == "A"
		isS := wordGrid[currRow-3][currColumn] == "S"
		if isM && isA && isS {
			matchCount++
		}
	}
	// ➡️
	if canCheckRight {
		isM := wordGrid[currRow][currColumn+1] == "M"
		isA := wordGrid[currRow][currColumn+2] == "A"
		isS := wordGrid[currRow][currColumn+3] == "S"
		if isM && isA && isS {
			matchCount++
		}
	}
	// ⬅️
	if canCheckLeft {
		isM := wordGrid[currRow][currColumn-1] == "M"
		isA := wordGrid[currRow][currColumn-2] == "A"
		isS := wordGrid[currRow][currColumn-3] == "S"
		if isM && isA && isS {
			matchCount++
		}
	}
	// ↘️
	if canCheckDown && canCheckRight {
		isM := wordGrid[currRow+1][currColumn+1] == "M"
		isA := wordGrid[currRow+2][currColumn+2] == "A"
		isS := wordGrid[currRow+3][currColumn+3] == "S"
		if isM && isA && isS {
			matchCount++
		}
	}
	// ↙️
	if canCheckDown && canCheckLeft {
		x := wordGrid[currRow+1][currColumn-1] == "M"
		x1 := wordGrid[currRow+2][currColumn-2] == "A"
		x2 := wordGrid[currRow+3][currColumn-3] == "S"
		if x && x1 && x2 {
			matchCount++
		}
	}
	// ↖️
	if canCheckUp && canCheckLeft {
		if wordGrid[currRow-1][currColumn-1] == "M" && wordGrid[currRow-2][currColumn-2] == "A" && wordGrid[currRow-3][currColumn-3] == "S" {
			matchCount++
		}
	}
	// ↗️
	if canCheckUp && canCheckRight {
		if wordGrid[currRow-1][currColumn+1] == "M" && wordGrid[currRow-2][currColumn+2] == "A" && wordGrid[currRow-3][currColumn+3] == "S" {
			matchCount++
		}
	}
	return matchCount
}
