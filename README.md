# Advent of Code 2026

Solutions in Go.

## Layout

```
dayNN/            one package per day (main.go)
internal/aoc/     shared helpers (input loading, etc.)
inputs/dayNN.txt  puzzle inputs — gitignored
scripts/new-day.sh
```

## Usage

```sh
./scripts/new-day.sh 1   # scaffold day01/
# save your input as inputs/day01.txt
go run ./day01           # print answers
```
