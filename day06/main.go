package main

import (
	"flag"
	"fmt"
	"maps"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

func main() {
	inputFile := flag.String("i", "./example.txt", "Path to the Input File")
	logMap := flag.Bool("log", false, "Show full Map at the end")
	pt2 := flag.Bool("pt2", false, "Enable part 2 computation")

	flag.Parse()

	data := readFile(*inputFile)

	start := time.Now()
	instructions := readInstructions(data)
	expandedInstructions := expandInstructions(instructions)

	lightsMap, coordinates := unfold(expandedInstructions)

	result := findMiddle(lightsMap)

	// Parte 2
	if *pt2 {
		pivotPoints := [][]int{{47, 30}, {29, 59}, {56, 35}}
		mapPoints := [][]int{coordinates[1], coordinates[2], coordinates[3]}
		mapSize := []int{len(lightsMap), len(lightsMap[0])}
		lineMapFlags := lineUp(pivotPoints, mapPoints, mapSize)
		real2026 := lineMapFlags.realPosition(coordinates[2026], mapSize)

		fmt.Println("2026 position:", real2026)
	}
	
	elapsed := time.Since(start)

	if *logMap {
		for i := range lightsMap {
			for j := 0; j < len(lightsMap[i]); j++ {
				fmt.Print(lightsMap[i][j])
				if j != len(lightsMap[i])-1 {
					fmt.Print("--")
				}
			}
			fmt.Print("\n")
			if i != len(lightsMap)-1 {
				for j := 0; j < len(lightsMap[i]); j++ {
					fmt.Print("|")
					if j != len(lightsMap[i])-1 {
						fmt.Print("  ")
					}
				}
			}
			fmt.Print("\n")
		}
	}
	fmt.Println("Middle:", result)
	fmt.Println("Execution time:", elapsed)
}

type lineMapFlags struct {
	axisInverted bool
	xMirrored    bool
	yMirrored    bool
	xTranslated  int
	yTranslated  int
}

func (mf lineMapFlags) realPosition(valueCoord, mapSize []int) []int  {
	result := slices.Clone(valueCoord)
	if mf.axisInverted {
		slices.Reverse(result)
	} 

	if mf.xMirrored {
		result[0] = mapSize[0] - result[0] -1
	}
	if mf.yMirrored {
		result[1] = mapSize[1] - result[1] -1
	}

	result[0] += mf.xTranslated
	result[1] += mf.yTranslated
	return result
}

func lineUp(pivotPoints, mapPoints [][]int, mapSize []int) lineMapFlags {
	xAxis, yAxis := 0, 1

	// check for axis inverted
	xDiffPivot, yDiffPivot := []int{}, []int{}
	diffMap := [][]int{}
	axisInverted := false
	for i := range len(pivotPoints) - 1 {
		diffPivot := math.Abs(float64(pivotPoints[i][xAxis] - pivotPoints[i+1][xAxis]))
		xdiffMap := math.Abs(float64(mapPoints[i][xAxis] - mapPoints[i+1][xAxis]))
		xDiffPivot = append(xDiffPivot, int(diffPivot))

		diffPivot = math.Abs(float64(pivotPoints[i][yAxis] - pivotPoints[i+1][yAxis]))
		ydiffMap := math.Abs(float64(mapPoints[i][yAxis] - mapPoints[i+1][yAxis]))
		yDiffPivot = append(yDiffPivot, int(diffPivot))

		diffMap = append(diffMap, []int{int(xdiffMap), int(ydiffMap)})
	}

	for _, v := range diffMap {
		if slices.Index(xDiffPivot, v[xAxis]) == -1 {
			axisInverted = true
			xAxis = 1
			yAxis = 0
			break
		}
	}

	xMirrored, yMirrored := false, false
	for i := range len(pivotPoints) -1 {
		pivot1 := pivotPoints[i]
		pivot2 := pivotPoints[i +1]
		map1 := mapPoints[i]
		map2 := mapPoints[i +1]
		if map2[xAxis] - map1[xAxis] != pivot2[0] - pivot1[0] {
			xMirrored = true
		}
		if  map2[yAxis] - map1[yAxis] != pivot2[1] - pivot1[1] {
			yMirrored = true
		}
	}

	xTranslated, yTranslated := 0, 0
	xp, yp, xm, ym := pivotPoints[0][0], pivotPoints[0][1], 0, 0

	if xMirrored {
		xm = mapSize[xAxis] - mapPoints[0][xAxis]-1
	} else {
		xm = mapPoints[0][xAxis]
	}
	if yMirrored {
		ym = mapSize[yAxis] - mapPoints[0][yAxis] -1
	} else {
		ym = mapPoints[0][yAxis]
	}

	xTranslated = xp - xm
	yTranslated = yp - ym

	return lineMapFlags{
		axisInverted: axisInverted,
		xMirrored:    xMirrored,
		yMirrored:    yMirrored,
		xTranslated:  xTranslated,
		yTranslated:  yTranslated,
	}
}

func findMiddle(lightsMap [][]int) int {
	sizerow := len(lightsMap)
	sizeColumn := len(lightsMap[0])

	return lightsMap[sizerow/2][sizeColumn/2]
}

func unfold(instructions map[int][]int) ([][]int, map[int][]int) {
	corners := []int{}
	knownCoordinates := make(map[int][]int) // map with position [i j]

	// find corners
	for k := range instructions {
		if len(instructions[k]) == 2 {
			corners = append(corners, k)
		}
	}

	knownCoordinates[corners[0]] = []int{0, 0}
	// make first lvl manually
	firstRight := instructions[corners[0]][0]
	firstDown := instructions[corners[0]][1]

	knownCoordinates[firstRight] = []int{0, 1}
	knownCoordinates[firstDown] = []int{1, 0}
	currents := []int{firstDown, firstRight}

	// calc positions
	for {
		next := processLvl(currents, instructions, knownCoordinates)

		if len(currents) == 0 {
			break
		}
		currents = next
	}

	// buildMap
	return buildMap(knownCoordinates), knownCoordinates
}

func buildMap(knownCoordinates map[int][]int) [][]int {
	maxi, maxj := 0, 0

	for _, coord := range knownCoordinates {
		if coord[0] > maxi {
			maxi = coord[0]
		}
		if coord[1] > maxj {
			maxj = coord[1]
		}
	}

	lightsMap := make([][]int, maxi+1)
	for i := range maxi + 1 {
		lightsMap[i] = make([]int, maxj+1)
	}

	for k, coord := range knownCoordinates {
		i, j := coord[0], coord[1]
		lightsMap[i][j] = k
	}

	return lightsMap
}

func processLvl(currents []int, instructions map[int][]int, knownCoordinates map[int][]int) []int {
	next := []int{}
	for _, v := range currents {
		for _, neihgbours := range instructions[v] {
			// check if seened
			if knownCoordinates[neihgbours] == nil {
				next = append(next, neihgbours)

				knownCoordinates[neihgbours] = findPosition(instructions, neihgbours, knownCoordinates)
			}
		}
	}
	return next
}

func findPosition(instructions map[int][]int, neihgbours int, knownCoordinates map[int][]int) []int {
	seenByPositions := [][]int{}
	sb := []int{}
	for _, seenBy := range instructions[neihgbours] {
		if knownCoordinates[seenBy] == nil {
			continue
		}

		seenByPositions = append(seenByPositions, knownCoordinates[seenBy])
		sb = append(sb, seenBy)
	}

	var i, j int
	if len(seenByPositions) == 1 {
		if seenByPositions[0][0] == 0 {
			j = seenByPositions[0][1] + 1
		}
		if seenByPositions[0][1] == 0 {
			i = seenByPositions[0][0] + 1
		}
	} else {
		i = max(seenByPositions[0][0], seenByPositions[1][0])
		j = max(seenByPositions[0][1], seenByPositions[1][1])
	}

	return []int{i, j}
}

func expandInstructions(instructions map[int][]int) map[int][]int {
	expanded := maps.Clone(instructions)

	for k := range instructions {
		for _, i := range instructions[k] {
			if expanded[i] == nil {
				expanded[i] = []int{k}
			} else {
				expanded[i] = append(expanded[i], k)
			}
		}
	}
	return expanded
}

func readInstructions(data []string) map[int][]int {
	instructions := make(map[int][]int)
	for _, d := range data {
		matches := strings.Split(d, "-")
		if len(matches) > 0 {
			k, v := matches[0], matches[1]
			vi := []int{}
			for i := range strings.SplitSeq(v, ",") {
				vi = append(vi, atoi(i))
			}

			instructions[atoi(k)] = vi
		}
	}
	return instructions
}

func atoi(s string) int {
	value, _ := strconv.Atoi(s)
	return value
}

func readFile(path string) []string {
	file, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}

	return strings.Split(strings.Trim(string(file), "\n"), "\n")
}
