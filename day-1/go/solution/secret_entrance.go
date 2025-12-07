package secret_entrance

import (
	"fmt"

	model "github.com/justint-rl/advent-of-code-2025/day-1/go/model"
)

type SecretEntrance interface {
	Part1(data []model.Rotation) int
	Part2(data []model.Rotation) int
}

type secretEntranceImpl struct{}

func New() SecretEntrance {
	return &secretEntranceImpl{}
}

const STARTING_ENTRANCE int = 50
const MIN_ENTRANCE int = 0
const MAX_ENTRANCE int = 99

func (s *secretEntranceImpl) Part1(rotations []model.Rotation) int {
	current_entrance := STARTING_ENTRANCE
	number_zeroes := 0
	for _, r := range rotations {
		fmt.Printf("Current step %d, %+v\n", current_entrance, r)
		current_entrance = s.processRotation(current_entrance, r)
		if current_entrance == 0 {
			number_zeroes += 1
		}
	}
	fmt.Printf("Final step %d\n", current_entrance)
	return number_zeroes
}

func (s *secretEntranceImpl) processRotation(entrance int, rotation model.Rotation) int {
	switch rotation.Direction {
	case model.Left:
		entrance = (entrance - rotation.Steps) % (MAX_ENTRANCE + 1)
	case model.Right:
		entrance = (entrance + rotation.Steps) % (MAX_ENTRANCE + 1)
	}
	return entrance
}

func (s *secretEntranceImpl) Part2(data []model.Rotation) int {
	return 0
}
