package main

import (
	"aoc/util"
	"fmt"
	"math"
)

type Pair struct {
	first, second int
}

var n, m int
var directions = [4][2]int{{-1, 0}, {0, 1}, {1, 0}, {0, -1}}

func isInside(x, y int) bool {
	return x >= 0 && x < n && y >= 0 && y < m
}

func bfs(src, dest Pair, grid []string) [][]int {
	dist := make([][]int, n)
	for i := range dist {
		dist[i] = make([]int, m)
		for j := range dist[i] {
			dist[i][j] = math.MaxInt64
		}
	}

	dist[src.first][src.second] = 0
	queue := []Pair{src}

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]

		for _, d := range directions {
			ni, nj := curr.first+d[0], curr.second+d[1]
			if isInside(ni, nj) && dist[ni][nj] > dist[curr.first][curr.second]+1 && grid[ni][nj] != '#' {
				dist[ni][nj] = dist[curr.first][curr.second] + 1
				queue = append(queue, Pair{ni, nj})
			}
		}
	}
	return dist
}

func solve(grid []string, x int) int {
	n = len(grid)
	m = len(grid[0])

	var src, dest Pair
	for i := 0; i < n; i++ {
		for j := 0; j < m; j++ {
			if grid[i][j] == 'S' {
				src = Pair{i, j}
			} else if grid[i][j] == 'E' {
				dest = Pair{i, j}
			}
		}
	}

	dist := bfs(src, dest, grid)
	aux := bfs(dest, src, grid)
	best := dist[dest.first][dest.second]

	ans := 0

	for i := 0; i < n; i++ {
		for j := 0; j < m; j++ {
			if grid[i][j] != '#' && dist[i][j] < math.MaxInt64 {
				queue := []Pair{{i, j}}
				neighbors := map[Pair]bool{}

				for k := 0; k < x; k++ {
					sz := len(queue)
					for sz > 0 {
						curr := queue[0]
						queue = queue[1:]
						sz--

						neighbors[curr] = true

						for _, d := range directions {
							ni, nj := curr.first+d[0], curr.second+d[1]
							next := Pair{ni, nj}
							if isInside(ni, nj) && !neighbors[next] {
								neighbors[next] = true
								queue = append(queue, next)
							}
						}
					}
				}

				for neighbor := range neighbors {
					if grid[neighbor.first][neighbor.second] != '#' {
						now := dist[i][j] + int(math.Abs(float64(neighbor.first-i))) + int(math.Abs(float64(neighbor.second-j))) + aux[neighbor.first][neighbor.second]
						if best-now >= 100 {
							ans++
						}
					}
				}
			}
		}
	}

	return ans
}

func main() {
	grid, _ := util.ReadMultiLinesFile()

	fmt.Println(solve(grid, 2))
	fmt.Println(solve(grid, 20))
}
