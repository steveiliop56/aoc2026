package shared

type Day interface {
	Part1(input []string) (int, error)
	Part2(input []string) (int, error)
}
