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
	//lines := strings.Split(strings.TrimSpace(input), "\n")
	//grid := make([][]rune, len(lines))
	//for i, line := range lines {
	//	grid[i] = []rune(line)
	//}
	//
	//trees := make([][]int, len(grid))
	//for i := 0; i < len(grid); i++ {
	//	for j := 0; j < len(grid[i]); j++ {
	//		if grid[i][j] == '#' {
	//			trees[i] = append(trees[i], j)
	//		}
	//	}
	//}
	//
	//squareCount := 0
	//for i := 0; i < len(trees)-1; i++ {
	//	for j := 0; j < len(trees[i])-1; j++ {
	//		for n := j + 1; n < len(trees[i]); n++ {
	//			length := (trees[i][n] + 1) - (trees[i][j] + 1)
	//			if len(grid) > i+length {
	//				if grid[i+length][trees[i][j]] == '#' {
	//					if grid[i+length][trees[i][n]] == '#' {
	//						squareCount += 1
	//					}
	//				}
	//			}
	//		}
	//	}
	//}
	return 0
}
