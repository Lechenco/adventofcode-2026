package main

import (
	"flag"
	"fmt"
	"math"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	SHOVEL = "SHOVEL"
)

func main() {
	inputFile := flag.String("i", "./example.txt", "Path to Input file")
	lookFor := flag.String("q", "SHOVEL", "Look for this ID")
	flag.Parse()

	data := readFile(*inputFile)
	instructions := getInstructions(data)
	start := time.Now()

	result := findId(instructions, *lookFor)

	elapse := time.Since(start)
	fmt.Println(*lookFor, "is in", result)
	fmt.Println("Execution time:", elapse)
}

func findId(instructions map[string][]string, lookFor string) []int {
	knownPositions := make(map[string][]int)
	f := newFinder(instructions, knownPositions)

	for i := 0; i < 50; i++ {
		for k, _ := range instructions {
			if f.knownPositions[k] != nil { continue }
			f.findPosition(k, []string{})
		}
		fmt.Println("Valores conhecidos at", i, len(f.knownPositions))

	}

	fmt.Println("Not founded")
	for k := range instructions {
		if f.knownPositions[k] == nil {
			fmt.Println(k, instructions[k])
		}
	}

	return nil
	// return f.findPosition(lookFor, []string{})
}

type finder struct {
	instructions   map[string][]string
	knownPositions map[string][]int
	glossary       map[string][]string
	atRe           *regexp.Regexp
	fromRe         *regexp.Regexp
	betweenRe      *regexp.Regexp
}

func extractWithRegex(re *regexp.Regexp, value string) []string {
	matches := re.FindAllStringSubmatch(value, -1)
	if len(matches) > 0 {
		return matches[0]
	}
	return []string{}
}

func (f finder) findPosition(value string, path []string) []int {
	if slices.Index(path, value) != -1 {
		fmt.Println("Loop founded", value, path)
		return nil
	}

	fmt.Println("Searching for:", value)
	if f.knownPositions[value] != nil {
		return f.knownPositions[value]
	}

	instrucs := f.instructions[value]

	aliases := f.glossary[value]
	if aliases != nil {
		for _, alias := range f.glossary[value] {
			if slices.Index(path, alias) != -1 {
				fmt.Println("Loop founded with aliases", value, alias, path)
				return nil
			}
			instrucs = append(instrucs, f.instructions[alias]...)
		}
		fmt.Println("Aliases", value, aliases)
	}

	if len(instrucs) == 0 {
		fmt.Println("no instructions founded. Trying to add new")
		f.addInstructionOf(value, path)
	}
	instrucs = f.instructions[value]

	var result []int
	var shouldReturn bool
	for _, valueIs := range instrucs {
		fmt.Println("Instruction founded", value, valueIs)
		result, shouldReturn = f.checkValueAt(valueIs, value)
		if shouldReturn {
			break
		}

		result, shouldReturn = f.checkValueFrom(valueIs, value, path)
		if shouldReturn {
			break
		}

		result, shouldReturn = f.checkValueBetween(valueIs, value, path)
		if shouldReturn {
			break
		}
	}
	if shouldReturn {
		f.knownPositions[value] = result
		for _, a := range aliases {
			f.knownPositions[a] = result
		}

		fmt.Println("Position founded", value, result)
		return result

	}
	fmt.Println("Not found to", value, instrucs)

	return nil
}

func (f finder) checkValueBetween(valueIs string, value string, path []string) ([]int, bool) {
	if between := extractWithRegex(f.betweenRe, valueIs); len(between) > 0 {
		value1, value2 := between[1], between[2]
		if slices.Index(path, value1) != -1 ||
			slices.Index(path, value2) != -1 {
			return nil, false
		}

		// newPath := append(path, value)
		pos1 := f.knownPositions[value1] //f.findPosition(value1, newPath)
		pos2 := f.knownPositions[value2] // f.findPosition(value2, newPath)
		if pos1 == nil || pos2 == nil {
			return nil, false
		}
		answer := calcBetween(pos1, pos2)

		return answer, true
	}
	return nil, false
}

func (f finder) checkValueFrom(valueIs string, value string, path []string) ([]int, bool) {
	if from := extractWithRegex(f.fromRe, valueIs); len(from) > 0 {
		howMuch := getPos(from[1])
		fromWho := from[2]
		if slices.Index(path, fromWho) != -1 {
			return nil, false
		}

		// newPath := append(path, value)
		pos := f.knownPositions[fromWho] // f.findPosition(fromWho, newPath)
		if pos == nil {
			return nil, false
		}
		answer := []int{
			pos[0] + howMuch[0],
			pos[1] + howMuch[1],
		}

		return answer, true
	}
	return nil, false
}

func (f finder) checkValueAt(valueIs string, value string) ([]int, bool) {
	if at := extractWithRegex(f.atRe, valueIs); len(at) > 0 {
		return getPos(at[1]), true
	}
	return nil, false
}

func (f finder) addInstructionOf(value string, path []string) {
	for k, v := range f.instructions {
		for _, instruc := range v {
			if slices.Index(strings.Fields(instruc), value) == -1 {
				continue
			}

			fmt.Println("Possible new instruction", k, instruc)
			var newInstruction []string
			newPath := append(path, value)
			if from := extractWithRegex(f.fromRe, instruc); len(from) > 0 {
				if from[2] == value {
					pos := getPos(from[1])

					newInstruction = []string{fmt.Sprintf("%d,%d from %s", -pos[0], -pos[1], k)}
				}
			}
			if between := extractWithRegex(f.betweenRe, instruc); len(between) > 0 {
				posK := f.findPosition(k, newPath)
				var posX []int
				var x string
				if between[1] == value {
					x = between[1]
					posX = f.findPosition(between[2], newPath)
				}
				if between[2] == value {
					x = between[2]
					posX = f.findPosition(between[1], newPath)
				}
				if posK == nil || posX == nil {
					return
				}
				if len(posK) != len(posX) {
					panic(fmt.Sprint("Lengths doesn't match", posK, posX))
				}

				posFrom1 := calcFrom(posK, posX)
				posFrom2 := calcFrom(posX, posK)
				newInstruction = []string{
					fmt.Sprintf("%d,%d from %s", posFrom1[0], posFrom1[1], k),
					fmt.Sprintf("%d,%d from %s", -2*posFrom2[0], -2*posFrom2[1], x),
				}
			}
			if len(newInstruction) > 0 {
				if f.instructions[value] == nil {
					f.instructions[value] = newInstruction
				} else {
					f.instructions[value] = append(f.instructions[value], newInstruction...)
				}
				fmt.Println("Added instruction:", value, f.instructions[value])
			}

		}
	}
}

func calcFrom(posK, posX []int) []int {
	return []int{
		posK[0] - posX[0],
		posK[1] - posX[1],
	}
}

func getPos(s string) []int {
	sep := strings.Split(strings.ReplaceAll(s, "+", ""), ",")
	v1, _ := strconv.Atoi(sep[0])
	v2, _ := strconv.Atoi(sep[1])

	return []int{v1, v2}
}

func calcBetween(pos1, pos2 []int) (result []int) {
	x1, x2, y1, y2 := pos1[0], pos2[0], pos1[1], pos2[1]

	dx := math.Abs(float64(x2) - float64(x1))
	dy := math.Abs(float64(y2) - float64(y1))

	var x, y int
	if x2 > x1 {
		x = x2 - int(dx)/2
	} else {
		x = x1 - int(dx)/2
	}

	if y2 > y1 {
		y = y2 - int(dy)/2
	} else {
		y = y1 - int(dy)/2
	}

	return []int{x, y}
}

func newFinder(instructions map[string][]string, knownPositions map[string][]int) finder {
	atRe := regexp.MustCompile(`at ([\d,]+)`)
	fromRe := regexp.MustCompile(`([\d\+\-,]+) from (\w+)`)
	betweenRe := regexp.MustCompile(`between (\w+) and (\w+)`)

	f := finder{
		instructions:   instructions,
		knownPositions: knownPositions,
		fromRe:         fromRe,
		atRe:           atRe,
		betweenRe:      betweenRe,
	}

	f.populateGlossary()
	fmt.Println("Glossary", len(f.glossary))
	return f
}

func (f *finder) populateGlossary() {
	glossary := make(map[string][]string)
	/*
		Tipos de aliases:
		A is between B and C
		D is between B and C -- D=A

		X is between Y and Z
		X is between W and Z -- W=Y
		X is between Y and A -- A=Z

		Y is +1,+2 from X
		J is +1,+2 from X -- J=Y
		Y is +1,+2 from Z -- Z=X
	*/
	for k1 := range f.instructions {
		for _, v1 := range f.instructions[k1] {
			for k2 := range f.instructions {
				for _, v2 := range f.instructions[k2] {
					if k1 == k2 {
						if strings.Contains(v1, "between") && strings.Contains(v2, "between") {
							between1 := extractWithRegex(f.betweenRe, v1)
							between2 := extractWithRegex(f.betweenRe, v2)

							if between1[1] == between2[1] {
								addToGlossary(glossary, between1[2], between2[2])
							}
							if between1[2] == between2[2] {
								addToGlossary(glossary, between1[1], between2[1])
							}
							continue
						}
					}

					if v1 == v2 { // betweens identicos
						addToGlossary(glossary, k1, k2)
						continue
					}

					if strings.Contains(v1, "from") && strings.Contains(v2, "from") {
						from1 := extractWithRegex(f.fromRe, v1)
						from2 := extractWithRegex(f.fromRe, v2)

						if from1[1] != from2[1] {
							continue
						}
						if k1 == k2 {
							addToGlossary(glossary, from1[2], from2[2])
							continue
						}
						if from1[2] == from2[2] {
							addToGlossary(glossary, k1, k2)
						}
					}
				}
			}
		}
	}
	f.glossary = glossary
}

func addToGlossary(glossary map[string][]string, k1, k2 string) {
	if k1 == k2 {
		return
	}
	if glossary[k1] == nil {
		glossary[k1] = []string{k2}
	} else {
		glossary[k1] = append(glossary[k1], k2)
	}

	if glossary[k2] == nil {
		glossary[k2] = []string{k1}
	} else {
		glossary[k2] = append(glossary[k2], k1)
	}
}

func getInstructions(data []string) map[string][]string {
	result := make(map[string][]string)
	for _, line := range data {
		aux := strings.Split(line, " is ")
		if result[aux[0]] == nil {
			result[aux[0]] = []string{aux[1]}
		} else {
			result[aux[0]] = append(result[aux[0]], aux[1])
		}
	}

	return result
}

func readFile(s string) []string {
	file, err := os.ReadFile(s)
	if err != nil {
		panic(err)
	}

	sanitize := strings.Trim(string(file), "\n")
	return strings.Split(sanitize, "\n")
}
