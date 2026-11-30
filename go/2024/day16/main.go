package main

import (
	"aoc/util"
	"container/heap"
	"fmt"
)

// Directions (East, South, West, North)
var directions = [4][2]int{
	{0, 1},  // East
	{1, 0},  // South
	{0, -1}, // West
	{-1, 0}, // North
}

const Inf int = 1e9 // A large number for "infinity"

// PriorityQueue holds the points for traversal
type PriorityQueue [][4]int

// Implement heap.Interface for PriorityQueue
func (pq PriorityQueue) Len() int {
	return len(pq)
}

func (pq PriorityQueue) Less(i, j int) bool {
	return pq[i][0] < pq[j][0] // Min-heap based on cost
}

func (pq PriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
}

func (pq *PriorityQueue) Push(x interface{}) {
	*pq = append(*pq, x.([4]int))
}

func (pq *PriorityQueue) Pop() interface{} {
	old := *pq
	n := len(old)
	item := old[n-1]
	*pq = old[0 : n-1]
	return item
}

// Solve the maze to find the lowest possible score (Part 1)
func solveMaze(maze []string) int {
	rows, cols := len(maze), len(maze[0])
	var start, end [2]int

	// Find start and end points
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			if maze[r][c] == 'S' {
				start = [2]int{r, c}
			} else if maze[r][c] == 'E' {
				end = [2]int{r, c}
			}
		}
	}

	// Initialize distance array
	dist := make([][][]int, rows)
	for i := range dist {
		dist[i] = make([][]int, cols)
		for j := range dist[i] {
			dist[i][j] = make([]int, 4)
			for d := 0; d < 4; d++ {
				dist[i][j][d] = Inf
			}
		}
	}

	// Initialize priority queue
	pq := &PriorityQueue{}
	heap.Init(pq)
	dist[start[0]][start[1]][0] = 0
	heap.Push(pq, [4]int{0, start[0], start[1], 0}) // [cost, row, col, direction]

	visited := make(map[string]bool)

	// Perform Dijkstra's algorithm
	for pq.Len() > 0 {
		curr := heap.Pop(pq).([4]int)
		cost, r, c, d := curr[0], curr[1], curr[2], curr[3]

		if r == end[0] && c == end[1] {
			return cost
		}

		stateKey := fmt.Sprintf("%d,%d,%d", r, c, d)
		if visited[stateKey] {
			continue
		}
		visited[stateKey] = true

		// Move forward
		dr, dc := directions[d][0], directions[d][1]
		nr, nc := r+dr, c+dc
		if nr >= 0 && nr < rows && nc >= 0 && nc < cols && maze[nr][nc] != '#' {
			newCost := cost + 1
			if newCost < dist[nr][nc][d] {
				dist[nr][nc][d] = newCost
				heap.Push(pq, [4]int{newCost, nr, nc, d})
			}
		}

		// Turn left
		leftDir := (d + 3) % 4
		leftCost := cost + 1000
		if leftCost < dist[r][c][leftDir] {
			dist[r][c][leftDir] = leftCost
			heap.Push(pq, [4]int{leftCost, r, c, leftDir})
		}

		// Turn right
		rightDir := (d + 1) % 4
		rightCost := cost + 1000
		if rightCost < dist[r][c][rightDir] {
			dist[r][c][rightDir] = rightCost
			heap.Push(pq, [4]int{rightCost, r, c, rightDir})
		}
	}

	return -1
}

// Solve Part 2: Count tiles on the best path
func solvePart2(maze []string) int {
	rows, cols := len(maze), len(maze[0])
	var start, end [2]int

	// Find start and end points
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			if maze[r][c] == 'S' {
				start = [2]int{r, c}
			} else if maze[r][c] == 'E' {
				end = [2]int{r, c}
			}
		}
	}

	// Initialize distance array
	dist := make([][][]int, rows)
	for i := range dist {
		dist[i] = make([][]int, cols)
		for j := range dist[i] {
			dist[i][j] = make([]int, 4)
			for d := 0; d < 4; d++ {
				dist[i][j][d] = Inf
			}
		}
	}

	// Initialize priority queue
	pq := &PriorityQueue{}
	heap.Init(pq)
	dist[start[0]][start[1]][0] = 0
	heap.Push(pq, [4]int{0, start[0], start[1], 0}) // [cost, row, col, direction]

	visited := make(map[string]bool)

	// Perform Dijkstra's algorithm
	for pq.Len() > 0 {
		curr := heap.Pop(pq).([4]int)
		cost, r, c, d := curr[0], curr[1], curr[2], curr[3]

		stateKey := fmt.Sprintf("%d,%d,%d", r, c, d)
		if visited[stateKey] {
			continue
		}
		visited[stateKey] = true

		// Move forward
		dr, dc := directions[d][0], directions[d][1]
		nr, nc := r+dr, c+dc
		if nr >= 0 && nr < rows && nc >= 0 && nc < cols && maze[nr][nc] != '#' {
			newCost := cost + 1
			if newCost < dist[nr][nc][d] {
				dist[nr][nc][d] = newCost
				heap.Push(pq, [4]int{newCost, nr, nc, d})
			}
		}

		// Turn left
		leftDir := (d + 3) % 4
		leftCost := cost + 1000
		if leftCost < dist[r][c][leftDir] {
			dist[r][c][leftDir] = leftCost
			heap.Push(pq, [4]int{leftCost, r, c, leftDir})
		}

		// Turn right
		rightDir := (d + 1) % 4
		rightCost := cost + 1000
		if rightCost < dist[r][c][rightDir] {
			dist[r][c][rightDir] = rightCost
			heap.Push(pq, [4]int{rightCost, r, c, rightDir})
		}
	}

	// Find the minimal cost at the end position
	minCostEnd := Inf
	for d := 0; d < 4; d++ {
		if dist[end[0]][end[1]][d] < minCostEnd {
			minCostEnd = dist[end[0]][end[1]][d]
		}
	}

	if minCostEnd == Inf {
		return 0
	}

	// Trace back the best path
	onBestPath := make([][]bool, rows)
	for i := range onBestPath {
		onBestPath[i] = make([]bool, cols)
	}
	queue := [][3]int{}
	for d := 0; d < 4; d++ {
		if dist[end[0]][end[1]][d] == minCostEnd {
			queue = append(queue, [3]int{end[0], end[1], d})
		}
	}

	visitedReverse := make(map[string]bool)

	// Reverse BFS to track the best path
	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]

		r, c, d := curr[0], curr[1], curr[2]
		onBestPath[r][c] = true
		costHere := dist[r][c][d]

		// Reverse move forward
		nr, nc := r-directions[d][0], c-directions[d][1]
		if nr >= 0 && nr < rows && nc >= 0 && nc < cols && maze[nr][nc] != '#' && dist[nr][nc][d] == costHere-1 {
			stateKey := fmt.Sprintf("%d,%d,%d", nr, nc, d)
			if !visitedReverse[stateKey] {
				visitedReverse[stateKey] = true
				queue = append(queue, [3]int{nr, nc, d})
			}
		}

		// Reverse turns
		for _, prevDir := range []int{(d + 3) % 4, (d + 1) % 4} {
			if dist[r][c][prevDir] == costHere-1000 {
				stateKey := fmt.Sprintf("%d,%d,%d", r, c, prevDir)
				if !visitedReverse[stateKey] {
					visitedReverse[stateKey] = true
					queue = append(queue, [3]int{r, c, prevDir})
				}
			}
		}
	}

	// Count tiles on the best path
	tilesOnBestPath := 0
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			if onBestPath[r][c] {
				tilesOnBestPath++
			}
		}
	}

	return tilesOnBestPath
}

func main() {
	mazeLines, err := util.ReadMultiLinesFile()
	if err != nil {
		fmt.Println("Error reading input:", err)
		return
	}

	// Solve Part 1
	part1Result := solveMaze(mazeLines)
	fmt.Printf("Lowest possible score (Part 1): %d\n", part1Result)

	// Solve Part 2
	part2Result := solvePart2(mazeLines)
	fmt.Printf("Number of tiles on the best path (Part 2): %d\n", part2Result)
}
