package day03

import "strings"

func (d *Day03) Part2(input []string) (int, error) {
	cols := make([][]string, 0)

	for _, line := range input {
		cols = append(cols, strings.Split(line, ""))
	}

	count := 0

	for ci, c := range cols {
		if ci+1 > len(cols) {
			break
		}
		next := cols[ci+1:]
		if len(next) < 1 {
			break
		}
		for ri := range c {
			if ri+1 > len(c) {
				break
			}
			depth := 0
			for depth < len(c)-ri+1 {
				if isSquare(c, next, ri, depth) {
					count++
				}
				depth++
			}
			count += rotated(cols, next, ci, ri)
		}
	}

	return count, nil
}

func rotated(cols [][]string, next [][]string, ci, ri int) int {
	if cols[ci][ri] != "#" {
		return 0
	}

	ar := make([][]string, 0)
	for _, n := range next {
		ar = append(ar, n[ri+1:])
	}

	cords := make([][2]int, 0)
	for cci, c := range ar {
		for rri, r := range c {
			if r == "#" {
				cords = append(cords, [2]int{cci + ci + 1, rri + ri + 1})
			}
		}
	}

	count := 0
	for _, c := range cords {
		// An LLM helped with the vector approach
		disx := c[1] - ri
		dixy := -(c[0] - ci)
		p1x := ci - disx
		p1y := ri - dixy
		p2x := c[0] - disx
		p2y := c[1] - dixy

		if p1x < 0 || p2x < 0 || p1x >= len(cols) || p2x >= len(cols) {
			continue
		}

		p1c := cols[p1x]
		p2c := cols[p2x]

		if p1y < 0 || p2y < 0 || p1y >= len(p1c) || p2y >= len(p2c) {
			continue
		}

		if p1c[p1y] == "#" && p2c[p2y] == "#" {
			count++
		}
	}

	return count
}
