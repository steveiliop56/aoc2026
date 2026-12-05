package day05

import (
	"strings"
)

func (d *Day05) Part1(input []string) (int, error) {
	actionsStr := strings.Split(input[0], " ")
	actions := make([]NumAction, 0)

	for _, i := range actionsStr {
		actions = append(actions, lex(i))
	}

	seen := make(map[int]any)
	recursep1(actions, seen, 0, 3)

	sum := 0

	for k := range seen {
		sum += k
	}

	return sum, nil
}

func recursep1(actions []NumAction, seen map[int]any, cur int, rem int) {
	if rem == 0 {
		return
	}

	for _, act := range actions {
		num := performAction(act, cur)
		seen[num] = struct{}{}
		recursep1(actions, seen, num, rem-1)
	}
}
