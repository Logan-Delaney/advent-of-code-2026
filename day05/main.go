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

func part1(buttons []string) int {
	var ops []op
	for _, button := range buttons {
		button = strings.Trim(button, "[]")
		buttonLength := len(button)
		switch {
		case button[0] == 'b':
			ops = append(ops,
				func(n int) int {
					s := strconv.Itoa(n)
					if len(s) == 1 {
						return 0
					}
					s = s[0 : len(s)-1]
					n, err := strconv.Atoi(s)
					if err != nil {
						panic(err)
					}
					return n
				},
			)

		case button[0] == '*':
			factor, err := strconv.Atoi(button[1:buttonLength])
			if err != nil {
				panic(err)
			}
			ops = append(ops,
				func(n int) int {
					return n * factor
				},
			)

		case button[0] == '/':
			divisor, err := strconv.Atoi(button[1:buttonLength])
			if err != nil {
				panic(err)
			}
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
					s = strings.ReplaceAll(s, a, b)
					n, err := strconv.Atoi(s)
					if err != nil {
						panic(err)
					}
					return n
				},
			)

		case button[0] == 'o':
			ops = append(ops,
				func(n int) int {
					s := strconv.FormatInt(int64(n), 8)
					n, err := strconv.Atoi(s)
					if err != nil {
						panic(err)
					}
					return n
				},
			)

		case len(button) == 1:
			ops = append(ops,
				func(n int) int {
					s := strconv.Itoa(n)
					s += string(button[0])
					n, err := strconv.Atoi(s)
					if err != nil {
						panic(err)
					}
					return n
				},
			)
		}
	}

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

	total := 0
	for result := range results {
		total += result
	}

	return total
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
	var ops []op
	for _, button := range buttons {
		button = strings.Trim(button, "[]")
		buttonLength := len(button)
		switch {
		case button[0] == 'b':
			ops = append(ops,
				func(n int) int {
					s := strconv.Itoa(n)
					if len(s) == 1 {
						return 0
					}
					s = s[0 : len(s)-1]
					n, err := strconv.Atoi(s)
					if err != nil {
						panic(err)
					}
					return n
				},
			)

		case button[0] == '*':
			factor, err := strconv.Atoi(button[1:buttonLength])
			if err != nil {
				panic(err)
			}
			ops = append(ops,
				func(n int) int {
					return n * factor
				},
			)

		case button[0] == '/':
			divisor, err := strconv.Atoi(button[1:buttonLength])
			if err != nil {
				panic(err)
			}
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
					s = strings.ReplaceAll(s, a, b)
					n, err := strconv.Atoi(s)
					if err != nil {
						panic(err)
					}
					return n
				},
			)

		case button[0] == 'o':
			ops = append(ops,
				func(n int) int {
					s := strconv.FormatInt(int64(n), 8)
					n, err := strconv.Atoi(s)
					if err != nil {
						panic(err)
					}
					return n
				},
			)

		case len(button) == 1:
			ops = append(ops,
				func(n int) int {
					s := strconv.Itoa(n)
					s += string(button[0])
					n, err := strconv.Atoi(s)
					if err != nil {
						panic(err)
					}
					return n
				},
			)
		}
	}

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

	finalResults := runAllOps(len(results), results, ops)
	total := 0
	for result := range finalResults {
		total += result
	}
	return total
}
