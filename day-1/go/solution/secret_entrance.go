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
		current_entrance, _ = s.processRotation(current_entrance, r)
		if current_entrance == 0 {
			number_zeroes += 1
		}
	}
	return number_zeroes
}

func (s *secretEntranceImpl) processRotation(entrance int, rotation model.Rotation) (int, int) {
	var newEntrance int = entrance
	zeroClicks := rotation.Steps / (MAX_ENTRANCE + 1)
	steps := rotation.Steps % (MAX_ENTRANCE + 1)
	switch rotation.Direction {
	case model.Left:
		newEntrance = entrance - steps
	case model.Right:
		newEntrance = entrance + steps
	}
	if entrance > 0 && newEntrance <= 0 {
		zeroClicks += 1
	}
	zeroClicks += newEntrance / (MAX_ENTRANCE + 1)
	newEntrance = ((MAX_ENTRANCE + 1) + newEntrance) % (MAX_ENTRANCE + 1)
	return newEntrance, zeroClicks
}

func (s *secretEntranceImpl) Part2(rotations []model.Rotation) int {
	// Need to change to support rotations that could go N rotations > 100
	currentEntrance := STARTING_ENTRANCE
	numberZeroClicks := 0
	for _, r := range rotations {
		if r.Steps <= 0 {
			continue
		}
		newEntrance, zeroClicks := s.processRotation(currentEntrance, r)
		fmt.Println(r, currentEntrance, newEntrance, zeroClicks)
		numberZeroClicks += zeroClicks
		currentEntrance = newEntrance
	}
	return numberZeroClicks
}
