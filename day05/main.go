package main

import (
	"flag"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	APPENDS   = `\[(\d+)\]`
	MULTIPLY  = `\[\*(\d+)\]`
	DIVIDE    = `\[\/(\d+)\]`
	REPLACE   = `\[(\d+)->(\d+)\]`
	OCTAL     = "[oct]"
	BACKSPACE = "[bksp]"
)

type Button struct {
	label ButtonLabel
	operation func(int) int
}

func (b Button) Press(display int) int {
	return b.operation(display)
}

type ButtonLabel string

func newButton(bl ButtonLabel ) Button {
	reAppend := regexp.MustCompile(APPENDS)
	if app := reAppend.FindStringSubmatch(string(bl)); len(app) > 0 {
		value, _ := strconv.ParseInt(app[1], 10, 32)
		return Button{
			label: bl,
			operation: func(display int) int {
 				return display*10 + int(value)
			},
		}
	}

	reMultiply := regexp.MustCompile(MULTIPLY)
	if mul := reMultiply.FindStringSubmatch(string(bl)); len(mul) > 0 {
		value, _ := strconv.ParseInt(mul[1], 10, 32)
		return Button{
			label: bl,
			operation: func(display int) int {
				return display * int(value)
			},
		}
	}

	reDivide := regexp.MustCompile(DIVIDE)
	if div := reDivide.FindStringSubmatch(string(bl)); len(div) > 0 {
		value, _ := strconv.ParseInt(div[1], 10, 32)
		return Button{
			label: bl,
			operation: func(display int) int {
				return display / int(value)
			},
		}
	}

	reReplace := regexp.MustCompile(REPLACE)
	if matches := reReplace.FindAllStringSubmatch(string(bl), -1); len(matches) > 0 {
		a, b := matches[0][1], matches[0][2]
		return Button{
			label: bl,
			operation: func(display int) int {
				result := strings.ReplaceAll(strconv.Itoa(display), a, b)
				value, _ := strconv.ParseInt(result, 10, 32)
				return int(value)
			},
		}
	}

	if bl == OCTAL {
		return Button{
			label: bl, 
			operation: func(display int) int {
				octalDisplay := strconv.FormatInt(int64(display), 8)
				value, _ := strconv.ParseInt(octalDisplay, 10, 32)
				return int(value)
			},
		}
	}

	if bl == BACKSPACE {
		return Button{
			label: bl,
			operation: func(display int) int {
				return display / 10
			},
		}
	}
	panic(fmt.Sprint("Operação não encontrada", bl))
}

func main() {
	inputFile := flag.String("i", "./example.txt", "Path to Input file")
	level := flag.Int("n", 3, "Levels to explore. -1 to go infinity")
	maxDisplay := flag.Int("max", 9999, "Max number at display, stop after that")
	log := flag.Bool("log", false, "Show buttons pressed log")

	flag.Parse()
	data := readFile(*inputFile)

	start := time.Now()

	buttons := getButtons(data)

	seen := make(map[int][]Button)
	pressButtons(seen, buttons, *level, *maxDisplay)
	
	var result int
	for k := range seen {
		if *log { fmt.Println("Display:", k, "Pressed", seen[k]) }
		result += k
	}
	elapsed := time.Since(start)

	fmt.Println("Result:", result)
	fmt.Println("Execution time:", elapsed)
}

func pressButtons(seen map[int][]Button, labels []Button, level, maxDisplay int) {
	// Variable to keep track of last iteration display values
	lastDisplays := map[int][]Button{ 0: {} }

	for l := level; l != 0; l-- {
		
		aux := make(map[int][]Button)
		
		for ld := range lastDisplays {
			// press all buttons to all previous displays
			for _, pressed := range labels { 
				newDisplay := pressed.Press(ld)
				aux[newDisplay] = append(lastDisplays[ld], pressed)
			}
		}

		lastDisplays = make(map[int][]Button)
		for result := range aux {
			// verify if result already exist before add to maps
			if result == 0 || result > maxDisplay || seen[result] != nil { continue }
			
			seen[result] = aux[result]
			lastDisplays[result] = aux[result]
		}
		if len(lastDisplays) == 0 { break }
	}
}

func getButtons(data string) []Button {
	labels := []Button{}

	for v := range strings.SplitSeq(data, " ") {
		labels = append(labels, newButton(ButtonLabel(v)))
	}
	return labels
}

func readFile(path string) string {
	file, err := os.ReadFile(path)

	if err != nil {
		panic(err)
	}

	return strings.Trim(string(file), "\n")
}
