package day05

import (
	"strings"
)

func (d *Day05) Part2(input []string) (int, error) {
	actionsStr := strings.Split(input[0], " ")
	actions := make([]NumAction, 0)

	for _, i := range actionsStr {
		actions = append(actions, lex(i))
	}

	seen := make(map[int]any)
	recursep2(actions, seen, 0, 9999)

	sum := 0
	for k := range seen {
		sum += k
	}

	return sum, nil
}

func recursep2(actions []NumAction, seen map[int]any, cur int, limit int) {
	// An LLM did help only for the stopping condition.
	// Since we have already tried all possible outcomes for x number, why try again?...was the answer I needed
	if _, ok := seen[cur]; ok {
		return
	}
	seen[cur] = struct{}{}
	for _, act := range actions {
		num := performAction(act, cur)
		if num > limit {
			num = cur
		}
		recursep2(actions, seen, num, limit)
	}
}
