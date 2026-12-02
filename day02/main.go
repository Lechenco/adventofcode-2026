package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"
)

func main() {
	waypoints := []rune{'r', 'o', 'y', 'g', 'b', 'v'}
	waypointIndex := 0

	maximize := flag.Bool("maximize", false, "Rearrange Input to max distance")
	flag.Parse()

	start := time.Now()
	program := getProgram()

	if *maximize {
		program = maximizeProgram(waypoints, program)
	}

	distance := calcDistance(program, waypoints, waypointIndex)
	
	elapsed := time.Since(start)
	fmt.Println(distance)
	fmt.Println("Execution time:", elapsed, len(program.String()))
}

func maximizeProgram(waypoints []rune, program strings.Builder) strings.Builder {
	var builder strings.Builder
	k := len(waypoints)

	for i := range waypoints {
		maxIndex := (k - i) % k

		count := strings.Count(program.String(), string(waypoints[maxIndex]))
		builder.WriteString(strings.Repeat(string(waypoints[maxIndex]), count))
	}

	program = builder
	return program
}

func calcDistance(program strings.Builder, waypoints []rune, waypointIndex int) int {
	var distance int
	k := len(waypoints)

	for _, c := range program.String() {
		index := slices.IndexFunc(waypoints, func(wp rune) bool { return wp == c })

		if index > waypointIndex {
			distance += index - waypointIndex
		} else {
			distance += k + index - waypointIndex
		}
		waypointIndex = index
	}
	return distance
}

func getProgram() strings.Builder {
	// Check if stdin is a pipe or terminal
	stat, err := os.Stdin.Stat()
	if err != nil {
		panic(err)
	}

	var data strings.Builder
	if (stat.Mode() & os.ModeCharDevice) == 0 { // if is 0, input is pipe

		// Read from linux pipe
		scanner := bufio.NewScanner(os.Stdin)
		for scanner.Scan() {
			data.WriteString(scanner.Text())
		}
		if err := scanner.Err(); err != nil {
			panic(err)
		}
	} else {
		var input string
		fmt.Scanln(&input)
		data.WriteString(input)
	}

	return data
}
