package day2

import (
	"fmt"
	"slices"
	"strings"
)

const testInput = `
roygbvroygbvroygbv
`

const waypoints = `roygbv`

func Run(input string, test bool) {
	if test {
		input = testInput
	}

	input = strings.TrimSpace(input)
	fmt.Printf("first: %d\n", first(input))
	fmt.Printf("second: %d\n", second(input))
}

func first(program string) int {
	distances := buildDistances()

	traveled := 0
	at := 'r'
	for _, next := range program {
		traveled += distances[at][next]
		at = next
	}

	return traveled
}

func second(program string) int {
	distances := buildDistances()
	s := []rune(program)
	slices.SortFunc(s, func(a, b rune) int {
		return distances['r'][b] - distances['r'][a]
	})

	return first(string(s))
}

func buildDistances() map[rune]map[rune]int {
	distances := make(map[rune]map[rune]int)
	for _, w1 := range waypoints {
		distances[w1] = make(map[rune]int, 0)
		for _, w2 := range waypoints {
			distances[w1][w2] = 0
		}
	}
	for i, a := range waypoints {
		for j, b := range waypoints {
			dist := j - i
			if dist <= 0 {
				dist += len(waypoints)
			}
			distances[a][b] = dist
		}
	}

	return distances
}
