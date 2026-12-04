package day04

import "strings"

func (d *Day04) Part2(input []string) (int, error) {
	joined := strings.Join(input, "")
	pattern := findPattern(joined)
	return len(pattern), nil
}
