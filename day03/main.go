package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"time"
)

func main() {
	input := flag.String("i", "./example_input.txt", "Input file")
	rotation := flag.Bool("rotation", false, "Enable rotated squares")
	flag.Parse()

	data := readFile(*input)

	start := time.Now()
	forest := [][]rune{}
	for row := range strings.SplitSeq(data, "\n") {
		if len(row) == 0 {
			continue
		}

		forestRow := []rune(row)
		forest = append(forest, forestRow)
	}

	nSquares := calcSquares(forest, *rotation)

	elapsed := time.Since(start)
	fmt.Println("Number of squares", nSquares)
	fmt.Println("Execution time", elapsed)
}

func calcSquares(forest [][]rune, rotation bool) int {
	maxSize := len(forest) + len(forest[0])

	var squares int
	for i, row := range forest {
		for j, r := range row {
			if !isTree(r) { continue }

			squares += calcSquaresRec(forest, i, j, maxSize, rotation)
		}
	}

	return squares
}

func calcSquaresRec(forest [][]rune, i, j, size int, rotation bool) int {
	if size == 0 { return 0 }

	var squares int
	if rotation {
		for k := range size {
			if isRotatedSquare(forest, i, j , size, k) {
				squares++
			}
		}
	} else {
		if isRotatedSquare(forest, i, j, size, 0) {
			squares++
		}
	}

	return squares + calcSquaresRec(forest, i, j, size -1, rotation)
}

func isRotatedSquare(forest [][]rune, i, j, size, rotation int) bool {
	i1, j1 := i + rotation, j + size -rotation
	i2, j2 := i + size -rotation, j -rotation
	i3, j3 := i + size, j + size -rotation*2  

	// Check boundaries
	if i1 >= len(forest) || j1 >= len(forest[0]) ||
		i2 < 0 || j2 < 0 ||
		i3 >= len(forest) {
			return false
		}

	return isTree(forest[i][j]) &&
		isTree(forest[i1][j1]) &&
		isTree(forest[i2][j2]) &&
		isTree(forest[i3][j3])
}

func isTree(r rune) bool { return r == '#' }

func readFile(s string) string {
	file, err := os.ReadFile(s)
	if err != nil {
		panic(err)
	}

	return string(file)
}

