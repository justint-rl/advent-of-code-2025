package model

import (
	"fmt"
	"strconv"
)

type Direction string

const (
	Left Direction = "L"
	Right Direction = "R"
	Unknown Direction = "UNKNOWN"
)

type Rotation struct {
	Direction Direction
	Steps int
}

func DirectionFromString(d string) (Direction, error) {
	switch d {
	case "L":
		return Left, nil
	case "R":
		return Right, nil
	default:
		return Unknown, fmt.Errorf("Failed to parse direction from string %s", d)
	}
}

func FromString(rotation string) (Rotation, error) {
	direction, err := DirectionFromString(string(rotation[0]))
	if err != nil {
		return Rotation{Direction: Unknown, Steps: 0}, err
	}
	stepStr := rotation[1:]
	steps, err := strconv.Atoi(stepStr)
	if err != nil {
		return Rotation{Direction: Unknown, Steps: 0}, err
	}
	return Rotation{Direction: direction, Steps: steps}, nil
}
