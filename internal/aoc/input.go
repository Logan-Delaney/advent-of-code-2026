// Package aoc holds small helpers shared across Advent of Code solutions.
package aoc

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// repoRoot returns the repository root, located relative to this source file
// so inputs resolve the same way from `go run` and `go test` (which runs in
// the package directory).
func repoRoot() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		panic("aoc: unable to determine source location")
	}
	return filepath.Join(filepath.Dir(file), "..", "..")
}

// InputPath returns the path to inputs/dayNN.txt for the given day.
func InputPath(day int) string {
	return filepath.Join(repoRoot(), "inputs", fmt.Sprintf("day%02d.txt", day))
}

// ReadInput returns the puzzle input for the given day with trailing
// whitespace trimmed. It panics if the file is missing.
func ReadInput(day int) string {
	b, err := os.ReadFile(InputPath(day))
	if err != nil {
		panic(fmt.Sprintf("aoc: reading input for day %d: %v", day, err))
	}
	return strings.TrimRight(string(b), "\r\n\t ")
}

// Lines splits s into lines.
func Lines(s string) []string {
	return strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
}
