package main

import (
	"aoc/util"
	"fmt"
)

func part1(lines []string) int {

	treeSquareCounter := 0

	for rowIdx, row := range lines {
		// fmt.Println(rowIdx, row)

		//  going through each point in the grid
		for colIdx, colPoint := range row {
			//  so i got a point on the grid right

			// check if it is a tree
			if colPoint != '#' {
				continue
			}

			// fmt.Println("item", string(colPoint), "position: (row ", rowIdx, ") (col", colIdx, ")")

			// now check for a possible squares for this point
			// remember to add the out of bounds check
			for size := 1; rowIdx+size < len(lines) && colIdx+size < len(lines[0]); size++ {
				// fmt.Println("  trying size", size)
				// four corners:
				topLeft := lines[rowIdx][colIdx]
				topRight := lines[rowIdx][colIdx+size]
				bottomLeft := lines[rowIdx+size][colIdx]
				bottomRight := lines[rowIdx+size][colIdx+size]

				// fmt.Printf("  corners: TL(%d,%d)=%v TR(%d,%d)=%v BL(%d,%d)=%v BR(%d,%d)=%v\n",
				// 	rowIdx, colIdx, string(topLeft),
				// 	rowIdx, colIdx+size, string(topRight),
				// 	rowIdx+size, colIdx, string(bottomLeft),
				// 	rowIdx+size, colIdx+size, string(bottomRight),
				// )

				if topLeft == '#' && topRight == '#' && bottomLeft == '#' && bottomRight == '#' {
					treeSquareCounter++
				}
			}

		}

	}

	return treeSquareCounter
}

func part2(lines []string) int {
	treeSquareCounter := 0

	numRows := len(lines)
	numCols := len(lines[0])

	// true only if (row, col) is inside the grid AND is a tree.
	// Corners can now land off any edge, including the left and the top.
	isTree := func(row, col int) bool {
		insideGrid := row >= 0 && row < numRows && col >= 0 && col < numCols
		return insideGrid && lines[row][col] == '#'
	}

	//  going through each point in the grid
	for rowIdx, row := range lines {
		for colIdx, colPoint := range row {
			// check if it is a tree
			if colPoint != '#' {
				continue
			}

			// the first side of the square goes from (rowIdx, colIdx)
			// "down stepsDown, right stepsRight".
			// stepsDown starts at 0 and stepsRight at 1 so each square is counted once.
			for stepsDown := 0; stepsDown < numRows; stepsDown++ {
				for stepsRight := 1; stepsRight < numCols; stepsRight++ {
					// walk around the square: each turn swaps the two step
					// counts and flips one direction
					secondRow, secondCol := rowIdx+stepsDown, colIdx+stepsRight
					thirdRow, thirdCol := secondRow+stepsRight, secondCol-stepsDown
					fourthRow, fourthCol := rowIdx+stepsRight, colIdx-stepsDown

					if isTree(secondRow, secondCol) && isTree(thirdRow, thirdCol) && isTree(fourthRow, fourthCol) {
						treeSquareCounter++
					}
				}
			}
		}
	}

	return treeSquareCounter
}

func main() {
	lines, err := util.ReadMultiLinesFile()
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("part 1:", part1(lines))
	fmt.Println("part 2:", part2(lines))
}
