package day01

import (
	"errors"
	"strconv"
)

type Day01 struct{}

type kv struct {
	key, value int
}

func createValuesKv(lines []string) ([]kv, error) {
	seen := make(map[int]int)

	for _, line := range lines {
		num, err := strconv.Atoi(line)
		if err != nil {
			return nil, err
		}
		seen[num]++
	}

	if len(seen) < 3 {
		return nil, errors.New("need at least 3 different nums")
	}

	var values []kv

	for k, v := range seen {
		values = append(values, kv{k, v})
	}

	return values, nil
}
