package main

import (
	"fmt"

	model "github.com/justint-rl/advent-of-code-2025/day-1/go/model"
	secretentrance "github.com/justint-rl/advent-of-code-2025/day-1/go/secret_entrance"
	fileprocessor "github.com/justint-rl/advent-of-code-2025/go_libs/file_processor"
)

func main() {
	fp := fileprocessor.New()
	// data := fp.LoadLines("day-1/go/input/sample.txt")
	// data := fp.LoadLines("day-1/go/input/sample_2.txt")
	data := fp.LoadLines("day-1/go/input/input.txt")
	rotations := make([]model.Rotation, 0, len(data))
	for _, d := range data {
		r, err := model.FromString(d)
		if err != nil {
			panic(err)
		}
		rotations = append(rotations, r)
	}
	se := secretentrance.New()

	// Part 1
	result1 := se.Part1(rotations)
	fmt.Printf("Part 1: %d\n", result1)

	// Part 2
	result2 := se.Part2(rotations)
	fmt.Printf("Part 2: %d\n", result2)
}
