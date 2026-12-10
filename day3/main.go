package day3

import (
	"fmt"

	"github.com/mbark/aoc2026/mapx"
)

const test1 = `
.#..#
.....
.....
.#..#
.....`

const test2 = `
#.###
.##.#
##.##
.#.#.
.##.#
`

const test3 = `
#.#.#
.....
#.#.#
.....
#.#.#`

const rotated = `
#.###
.##.#
##.##
.#.#.
.##.#
`

func Run(input string, test bool) {
	if test {
		input = rotated
	}

	m := mapx.New(input, func(x, y int, b byte) byte { return b })
	fmt.Printf("first: %d\n", first(m))
	fmt.Printf("second: %d\n", second(m))
}

func first(m mapx.Map[byte]) int {
	var cubes int
	for c := range m.IterHorizontal() {
		if m.At(c) != '#' {
			continue
		}

		for diff := 1; c.X+diff < m.Columns; diff++ {
			if hasCube(m, c, diff) {
				cubes++
			}
		}
	}

	return cubes
}

func hasCube(m mapx.Map[byte], at mapx.Coordinate, diff int) bool {
	ne := m.AtSafe(mapx.C(at.X+diff, at.Y))
	se := m.AtSafe(mapx.C(at.X+diff, at.Y+diff))
	sw := m.AtSafe(mapx.C(at.X, at.Y+diff))
	return ne == '#' && se == '#' && sw == '#'
}

func second(m mapx.Map[byte]) int {
	var cubes int
	for c := range m.IterHorizontal() {
		if m.At(c) != '#' {
			continue
		}

		for diffX := 1; c.X+diffX < m.Columns; diffX++ {
			for diffY := 0; c.Y+diffY < m.Rows; diffY++ {
				if hasRotatedCube(m, c, diffX, diffY) {
					cubes++
				}
			}
		}
	}

	return cubes
}

func hasRotatedCube(m mapx.Map[byte], at mapx.Coordinate, diffX, diffY int) bool {
	ne := at.Add(mapx.C(diffX, diffY))
	se := ne.Add(mapx.C(-diffY, diffX))
	sw := se.Sub(mapx.C(diffX, diffY))

	return m.AtSafe(ne) == '#' && m.AtSafe(se) == '#' && m.AtSafe(sw) == '#'
}
