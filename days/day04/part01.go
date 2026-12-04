package day04

import "strings"

func (d *Day04) Part1(input []string) (int, error) {
	count := 0

	for _, line := range input {
		pattern := findPattern(line)
		count += len(pattern)
		continue
	}

	return count, nil
}

func findPattern(line string) string {
	if strings.Count(line, "?") == len(line) {
		return "x"
	}

	chars := strings.Split(line, "")

	known := make([]int, 0)
	for idx, c := range chars {
		if c != "?" {
			known = append(known, idx)
		}
	}

	pattern := make([]string, 0)

	for i := range chars {
		cnf := make(map[int]string)
		vd := true

		for _, k := range known {
			// An LLM helped with the modulo approach
			pos := k % (i + 1)

			if c, ok := cnf[pos]; ok && c != chars[k] {
				vd = false
				break
			}

			cnf[pos] = chars[k]
		}

		if vd {
			for x := 0; x < i+1; x++ {
				char, ok := cnf[x]
				if ok {
					pattern = append(pattern, char)
					continue
				}
				pattern = append(pattern, "x")
			}
			break
		}
	}

	return strings.Join(pattern, "")
}
