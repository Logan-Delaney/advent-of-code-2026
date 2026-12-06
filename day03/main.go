package main

import (
	"fmt"
	"strings"

	"github.com/Logan-Delaney/advent-of-code-2026/internal/aoc"
)

func main() {
	input := aoc.ReadInput(3)
	fmt.Println("Part 1:", part1(input))
	fmt.Println("Part 2:", part2(input))
}

func parse(input string) ([][]rune, [][]int) {
	lines := strings.Split(strings.TrimSpace(input), "\n")
	grid := make([][]rune, len(lines))
	for i, line := range lines {
		grid[i] = []rune(line)
	}

	trees := make([][]int, len(grid))
	for i := 0; i < len(grid); i++ {
		for j := 0; j < len(grid[i]); j++ {
			if grid[i][j] == '#' {
				trees[i] = append(trees[i], j)
			}
		}
	}
	return grid, trees
}

func isTree(grid [][]rune, r, c int) bool {
	return r >= 0 && r < len(grid) && c >= 0 && c < len(grid[r]) && grid[r][c] == '#'
}

func part1(input string) int {
	grid, trees := parse(input)

	squareCount := 0
	for i := 0; i < len(trees)-1; i++ {
		for j := 0; j < len(trees[i])-1; j++ {
			for n := j + 1; n < len(trees[i]); n++ {
				length := trees[i][n] - trees[i][j]
				if isTree(grid, i+length, trees[i][j]) && isTree(grid, i+length, trees[i][n]) {
					squareCount++
				}
			}
		}
	}
	return squareCount
}

func part2(input string) int {
	grid, trees := parse(input)

	squareCount := part1(input)
	for row := 0; row < len(trees)-1; row++ {
		for _, x := range trees[row] {
			for newRow := row + 1; newRow <= row+(len(trees)-row)/2; newRow++ {
				down := newRow - row
				for _, newX := range trees[newRow] {
					if newX <= x-down {
						across := x - newX
						if isTree(grid, row+across, x+down) && isTree(grid, newRow+across, newX+down) {
							squareCount++
						}
					} else if newX > x+down {
						across := newX - x
						if isTree(grid, row+across, x-down) && isTree(grid, newRow+across, newX-down) {
							squareCount++
						}
					}
				}
			}
		}
	}
	return squareCount
}
