package day02

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

func (d *Day02) Part2(input []string) (int, error) {
	if len(input) <= 0 || len(input) > 1 {
		return 0, errors.New("need exactly 1 line")
	}

	// strip the current pos
	chars := strings.Split(input[0], "")
	prog := make([]string, 0)
	cur := "r"

	for len(chars) > 0 {
		idx := slices.Index(waypointBlock, cur)
		if idx == -1 {
			return 0, fmt.Errorf("char %s not found", cur)
		}

		blk := waypointBlock[idx:]
		blk = append(blk, waypointBlock[:idx+1]...)
		cpy := make([]string, len(blk))
		cpy = append(cpy, blk...)
		slices.Reverse(cpy)

		for _, c := range cpy {
			cidx := slices.Index(chars, c)
			if cidx != -1 {
				chars = append(chars[:cidx], chars[cidx+1:]...)
				cur = blk[len(blk)-1]
				prog = append(prog, cur)
				break
			}
			blk = blk[:len(blk)-1]
		}

	}

	progstr := strings.Join(prog, "")
	proglines := []string{progstr}

	return d.Part1(proglines)
}
