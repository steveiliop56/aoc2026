package day01

import (
	"cmp"
	"slices"
)

func (d *Day01) Part2(input []string) (int, error) {
	values, err := createValuesKv(input)
	if err != nil {
		return 0, err
	}
	slices.SortFunc(values, func(a, b kv) int {
		return cmp.Compare(a.value, b.value)
	})
	return values[0].key * values[1].key * values[2].key, nil
}
