package day02

import (
	"errors"
	"slices"
	"strings"
)

func (d *Day02) Part1(input []string) (int, error) {
	if len(input) <= 0 || len(input) > 1 {
		return 0, errors.New("need exactly 1 line")
	}

	chars := strings.Split(input[0], "")
	// we start at r so we remove it from the initial block
	block := waypointBlock[1:]
	count := 0

	for _, c := range chars {
		idx := slices.Index(block, c)

		if idx != -1 {
			count += idx + 1
			// always skip the current char
			block = block[idx+1:]
			continue
		}

		count += len(block)
		block = waypointBlock

		idx = slices.Index(block, c)

		if idx == -1 {
			return 0, errors.New("char not found")
		}

		count += idx + 1
		block = block[idx+1:]
	}

	return count, nil
}
