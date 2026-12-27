package day4

import (
	"fmt"
	"math"
	"strings"

	"github.com/mbark/aoc2026/util"
)

const testInput = `
rgbrgbrgbr
?rv
o??v???y
??bg?v??
??b?????
???
`

func Run(input string, test bool) {
	if test {
		input = testInput
	}

	var barcodes [][]byte
	for _, l := range util.ReadInput(input, "\n") {
		barcodes = append(barcodes, []byte(l))
	}

	fmt.Printf("first: %d\n", first(barcodes))
	fmt.Printf("second: %d\n", second(barcodes))
}

func first(barcodes [][]byte) int {
	var instructions int
	for _, barcode := range barcodes {
		min := build(barcode)
		instructions += min
	}

	return instructions
}

func second(barcodes [][]byte) int {
	var instructions int
	var bc strings.Builder
	for _, c := range barcodes {
		bc.Write(c)
	}
	barcode := bc.String()
	min := build([]byte(barcode))
	instructions += min

	return instructions
}

func build(barcode []byte) int {
	for i := 1; i <= len(barcode); i++ {
		subset := barcode[:i]
		matches := true
		for idx := range subset {
			if !everyMatches(barcode, subset, idx) {
				matches = false
				break
			}
		}
		if matches {
			return len(subset)
		}
	}

	return math.MaxInt
}

func everyMatches(barcode, subset []byte, idx int) bool {
	chars := make(map[byte]bool)
	for i := 0; ; i++ {
		at := idx + i*len(subset)
		if at >= len(barcode) {
			break
		}
		chars[barcode[at]] = true
	}
	delete(chars, '?')
	return len(chars) <= 1
}
