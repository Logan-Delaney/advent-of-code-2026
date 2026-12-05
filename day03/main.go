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

func part1(input string) int {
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

	squareCount := 0
	for i := 0; i < len(trees)-1; i++ {
		for j := 0; j < len(trees[i])-1; j++ {
			for n := j + 1; n < len(trees[i]); n++ {
				length := (trees[i][n] + 1) - (trees[i][j] + 1)
				if len(grid) > i+length {
					if grid[i+length][trees[i][j]] == '#' {
						if grid[i+length][trees[i][n]] == '#' {
							squareCount += 1
						}
					}
				}
			}
		}
	}
	return squareCount
}

func part2(input string) int {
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

	squareCount := 0
	for i := 0; i < len(trees)-1; i++ {
		for j := 0; j < len(trees[i])-1; j++ {
			for n := j + 1; n < len(trees[i]); n++ {
				length := (trees[i][n] + 1) - (trees[i][j] + 1)
				if len(grid) > i+length {
					if grid[i+length][trees[i][j]] == '#' {
						if grid[i+length][trees[i][n]] == '#' {
							squareCount += 1
						}
					}
				}
			}
		}
	}

	for row := 0; row < len(trees)-1; row++ {
		for tree := 0; tree < len(trees[row]); tree++ {
			x := trees[row][tree]
			for newRow := row + 1; newRow < (row+(len(trees)-row)/2)+1; newRow++ {
				for newX := 0; newX <= x-(newRow-row); newX++ {
					//if grid[newRow][newX] == '#' && x+(x-newX) <= len(grid[newRow])-1 && newRow+x-newX < len(grid) && newRow-row == x-newX {
					//	if grid[newRow][x+(x-newX)] == '#' {
					//		if grid[newRow+x-newX][x] == '#' {
					//			squareCount += 1
					//		}
					//	}
					//}
					if grid[newRow][newX] == '#' && row+x-newX < len(grid) && x+newRow-row < len(grid[newRow]) {
						if grid[row+x-newX][x+newRow-row] == '#' && row+x-newX+newRow-row < len(grid) {
							if grid[row+x-newX+newRow-row][x+newRow-row-(x-newX)] == '#' {
								squareCount += 1
							}
						}
					}
				}
				for newX := x + (newRow - row) + 1; newX < len(grid[row]); newX++ {
					if grid[newRow][newX] == '#' && row+newX-x < len(grid) && x-(newRow-row) >= 0 {
						if grid[row+newX-x][x-(newRow-row)] == '#' && newRow+newX-x < len(grid) {
							if grid[newRow+newX-x][newX-(newRow-row)] == '#' {
								squareCount += 1
							}
						}
					}
				}
			}
		}
	}
	return squareCount
}
