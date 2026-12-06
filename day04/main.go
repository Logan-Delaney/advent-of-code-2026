package main

import (
	"fmt"
	"strings"

	"github.com/Logan-Delaney/advent-of-code-2026/internal/aoc"
)

func main() {
	input := aoc.ReadInput(4)
	lines := aoc.Lines(input)
	fmt.Println("Part 1:", part1(lines))
	fmt.Println("Part 2:", part2(lines))
}

func instructionCount(instructionSet string) int {
	unique := map[byte]bool{}
	for i := 0; i < len(instructionSet); i++ {
		unique[instructionSet[i]] = true
	}
	uniqueCount := len(unique)
	if strings.ContainsRune(instructionSet, '?') {
		uniqueCount -= 1
	}
	if uniqueCount == 0 {
		return 1
	}
outer:
	for i := uniqueCount; i <= len(instructionSet); i++ {
		var chunks []string
		for start := 0; start < len(instructionSet); start += i {
			end := min(start+i, len(instructionSet))
			chunks = append(chunks, instructionSet[start:end])
		}
		for j, chunk := range chunks {
			for n := j + 1; n < len(chunks); n++ {
				for m := 0; m < len(chunks[n]); m++ {
					if chunk[m] != chunks[n][m] && chunk[m] != '?' && chunks[n][m] != '?' {
						continue outer
					}
				}
			}
		}
		return i
	}
	return 0
}

func part1(input []string) int {
	totalInstructionCount := 0
	for _, instructionSet := range input {
		totalInstructionCount += instructionCount(instructionSet)
	}
	return totalInstructionCount
}

func part2(input []string) int {
	return instructionCount(strings.Join(input, ""))
}
