package day1

import (
	"fmt"
	"slices"

	"github.com/mbark/aoc2026/fns"
	"github.com/mbark/aoc2026/util"
)

const testInput = `
57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76
`

func Run(input string, test bool) {
	if test {
		input = testInput
	}

	numbers := fns.Map(util.ReadInput(input, "\n"), func(t string) int {
		return util.Str2Int(t)
	})

	fmt.Printf("first: %d\n", first(numbers))
	fmt.Printf("second: %d\n", second(numbers))
}

func first(numbersRaw []int) int {
	numbers := util.CopyList(numbersRaw)
	count := make(map[int]int)
	for _, n := range numbers {
		count[n]++
	}

	uniq := fns.Keys(count)
	slices.SortFunc(uniq, func(a, b int) int {
		return count[b] - count[a]
	})
	return uniq[0] * uniq[1] * uniq[2]
}

func second(numbersRaw []int) int {
	numbers := util.CopyList(numbersRaw)
	count := make(map[int]int)
	for _, n := range numbers {
		count[n]++
	}

	uniq := fns.Keys(count)
	slices.SortFunc(uniq, func(a, b int) int {
		return count[a] - count[b]
	})
	return uniq[0] * uniq[1] * uniq[2]
}
