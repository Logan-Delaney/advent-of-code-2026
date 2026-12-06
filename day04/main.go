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

func part1(input []string) int {
	totalInstructionCount := 0
	for _, instructionSet := range input {
		unique := map[byte]bool{}
		for i := 0; i < len(instructionSet); i++ {
			unique[instructionSet[i]] = true
		}
		uniqueCount := len(unique)
		if strings.ContainsRune(instructionSet, '?') {
			uniqueCount -= 1
		}
		if uniqueCount == 0 {
			totalInstructionCount += 1
			continue
		}
		for i := uniqueCount; i <= len(instructionSet); i++ {
			chunksMatch := true
			var chunks []string
			for start := 0; start < len(instructionSet); start += i {
				end := min(start+i, len(instructionSet))
				chunk := instructionSet[start:end]
				chunks = append(chunks, chunk)
			}
			for j, chunk := range chunks {
				for n := j + 1; n < len(chunks); n++ {
					for m := 0; m < len(chunks[n]); m++ {
						if chunk[m] != chunks[n][m] && chunk[m] != '?' && chunks[n][m] != '?' {
							chunksMatch = false
						}
					}
				}
			}
			if chunksMatch {
				totalInstructionCount += i
				break
			}
		}
	}
	return totalInstructionCount
}

func part2(input []string) int {
	totalInstructionCount := 0
	joined := strings.Join(input, "")
	unique := map[byte]bool{}
	for i := 0; i < len(joined); i++ {
		unique[joined[i]] = true
	}
	uniqueCount := len(unique)
	if strings.ContainsRune(joined, '?') {
		uniqueCount -= 1
	}
	if uniqueCount == 0 {
		totalInstructionCount += 1
	}
	for i := uniqueCount; i <= len(joined); i++ {
		chunksMatch := true
		var chunks []string
		for start := 0; start < len(joined); start += i {
			end := min(start+i, len(joined))
			chunk := joined[start:end]
			chunks = append(chunks, chunk)
		}
		for j, chunk := range chunks {
			for n := j + 1; n < len(chunks); n++ {
				for m := 0; m < len(chunks[n]); m++ {
					if chunk[m] != chunks[n][m] && chunk[m] != '?' && chunks[n][m] != '?' {
						chunksMatch = false
					}
				}
			}
		}
		if chunksMatch {
			totalInstructionCount += i
			break
		}
	}
	return totalInstructionCount
}
