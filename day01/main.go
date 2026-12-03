package main

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strconv"

	"github.com/Logan-Delaney/advent-of-code-2026/internal/aoc"
)

func main() {
	input := aoc.ReadInput(1)
	lines := aoc.Lines(input)
	counts := getCounts(lines)
	sortedKeys := sortKeys(counts)
	fmt.Println("Part 1:", part1(sortedKeys))
	fmt.Println("Part 2:", part2(sortedKeys))
}

func getCounts(input []string) map[string]int {
	counts := make(map[string]int)
	for _, id := range input {
		counts[id]++
	}
	return counts
}

func sortKeys(counts map[string]int) []string {
	keys := slices.Collect(maps.Keys(counts))

	slices.SortFunc(keys, func(a, b string) int {
		return cmp.Compare(counts[b], counts[a])
	})
	return keys
}

func part1(keys []string) int {
	result := 1

	for i := 0; i < 3; i++ {
		n, err := strconv.Atoi(keys[i])
		if err != nil {
			panic(err)
		}
		result *= n
	}

	return result
}

func part2(keys []string) int {
	result := 1

	for i := len(keys) - 1; i >= len(keys)-3; i-- {
		n, err := strconv.Atoi(keys[i])
		if err != nil {
			panic(err)
		}
		result *= n
	}

	return result
}
