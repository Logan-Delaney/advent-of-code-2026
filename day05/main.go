package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/Logan-Delaney/advent-of-code-2026/internal/aoc"
)

func main() {
	input := aoc.ReadInput(5)
	buttons := strings.Fields(input)
	fmt.Println(buttons)
	fmt.Println("Part 1:", part1(buttons))
	fmt.Println("Part 2:", part2(buttons))
}

type op func(int) int

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

func parseOps(buttons []string) []op {
	var ops []op
	for _, button := range buttons {
		button = strings.Trim(button, "[]")
		switch {
		case button[0] == 'b':
			ops = append(ops,
				func(n int) int {
					s := strconv.Itoa(n)
					if len(s) == 1 {
						return 0
					}
					return must(strconv.Atoi(s[0 : len(s)-1]))
				},
			)

		case button[0] == '*':
			factor := must(strconv.Atoi(button[1:]))
			ops = append(ops,
				func(n int) int {
					return n * factor
				},
			)

		case button[0] == '/':
			divisor := must(strconv.Atoi(button[1:]))
			ops = append(ops,
				func(n int) int {
					return n / divisor
				},
			)

		case strings.Contains(button, "->"):
			a, b, _ := strings.Cut(button, "->")
			ops = append(ops,
				func(n int) int {
					s := strconv.Itoa(n)
					return must(strconv.Atoi(strings.ReplaceAll(s, a, b)))
				},
			)

		case button[0] == 'o':
			ops = append(ops,
				func(n int) int {
					return must(strconv.Atoi(strconv.FormatInt(int64(n), 8)))
				},
			)

		case len(button) == 1:
			ops = append(ops,
				func(n int) int {
					s := strconv.Itoa(n) + string(button[0])
					return must(strconv.Atoi(s))
				},
			)
		}
	}
	return ops
}

func threePresses(ops []op) map[int]bool {
	results := map[int]bool{}
	for _, op := range ops {
		results[op(0)] = true
		for _, op2 := range ops {
			results[op(op2(0))] = true
			for _, op3 := range ops {
				results[op(op2(op3(0)))] = true
			}
		}
	}
	return results
}

func sum(results map[int]bool) int {
	total := 0
	for result := range results {
		total += result
	}
	return total
}

func part1(buttons []string) int {
	return sum(threePresses(parseOps(buttons)))
}

func runAllOps(resultsLength int, results map[int]bool, ops []op) map[int]bool {
	for result, _ := range results {
		for _, op := range ops {
			output := op(result)
			s := strconv.Itoa(output)
			if len(s) < 5 {
				results[output] = true
			}
		}
	}
	if resultsLength == len(results) {
		return results
	}
	return runAllOps(len(results), results, ops)
}

func part2(buttons []string) int {
	ops := parseOps(buttons)
	results := threePresses(ops)
	return sum(runAllOps(len(results), results, ops))
}
