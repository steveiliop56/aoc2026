package day03

import "strings"

func (d *Day03) Part1(input []string) (int, error) {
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
		}
	}

	return count, nil
}

func isSquare(col []string, next [][]string, idx int, depth int) bool {
	if idx >= len(col) {
		return false
	}
	if idx+depth+1 >= len(col) {
		return false
	}
	if depth >= len(next) {
		return false
	}
	if idx+depth+1 >= len(next[depth]) {
		return false
	}
	return col[idx] == "#" &&
		col[idx+depth+1] == "#" &&
		next[depth][idx] == "#" &&
		next[depth][idx+depth+1] == "#"
}
