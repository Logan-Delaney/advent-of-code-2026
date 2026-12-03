#!/usr/bin/env bash
# Scaffold a new day: ./scripts/new-day.sh 3
set -euo pipefail

if [[ $# -ne 1 ]]; then
  echo "usage: $0 <day>" >&2
  exit 1
fi

day=$((10#$1))
dir=$(printf "day%02d" "$day")
root=$(cd "$(dirname "$0")/.." && pwd)

if [[ -e "$root/$dir" ]]; then
  echo "$dir already exists" >&2
  exit 1
fi

mkdir -p "$root/$dir"

cat > "$root/$dir/main.go" <<GO
package main

import (
	"fmt"

	"github.com/Logan-Delaney/advent-of-code-2026/internal/aoc"
)

func main() {
	input := aoc.ReadInput($day)
	fmt.Println("Part 1:", part1(input))
	fmt.Println("Part 2:", part2(input))
}

func part1(input string) int {
	return 0
}

func part2(input string) int {
	return 0
}
GO

echo "Created $dir/ — save your input as inputs/$dir.txt"
