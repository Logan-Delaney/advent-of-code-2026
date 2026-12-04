package main

import (
	"fmt"
	"slices"

	"github.com/Logan-Delaney/advent-of-code-2026/internal/aoc"
)

func main() {
	input := aoc.ReadInput(2)
	fmt.Println("Part 1:", part1(input))
	fmt.Println("Part 2:", part2(input))
}

func part1(input string) int {
	formattedInput := []rune(input)
	template := []rune("roygbv")
	totalDistance := 0
	previousIndex := 0
	nextIndex := 0
	for _, char := range formattedInput {
		nextIndex = slices.Index(template, char)
		if nextIndex == previousIndex {
			totalDistance += len(template)
		} else {
			totalDistance += (nextIndex - previousIndex + len(template)) % len(template)
		}
		previousIndex = nextIndex
	}
	return totalDistance
}

func part2(input string) int {
	availableCharacters := []rune(input)
	template := []rune("roygbv")
	previousIndex := 0
	totalDistance := 0

	for len(availableCharacters) > 0 {
		for offset := 0; offset < len(template); offset++ {
			candidate := (previousIndex - offset + len(template)) % len(template)
			i := slices.Index(availableCharacters, template[candidate])
			if i == -1 {
				continue
			}
			availableCharacters = slices.Delete(availableCharacters, i, i+1)
			if candidate == previousIndex {
				totalDistance += len(template)
				break
			}
			totalDistance += (candidate - previousIndex + len(template)) % len(template)
			previousIndex = candidate
			break
		}
	}
	return totalDistance
}
