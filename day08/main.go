package main

import (
	"flag"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

func main() {
	inputFile := flag.String("i", "./example.txt", "Path to Input File")
	addToStart := flag.Int("a", 0, "Add integer to 'Password start' input value")
	flag.Parse()

	data := readFile(*inputFile)
	params := getParams(data)
	params.startAt += *addToStart

	start := time.Now()

	fmt.Println(params)
	acc := 0
	i := 1
	for  ; acc < params.startAt; i++ {
		acc += i
	}
	fmt.Println("Accumulator", acc, i)
	password := generatePassword(params)

	elapsed := time.Since(start)
	fmt.Println("Password:", password)
	fmt.Println("Execution time:", elapsed)
}

func generatePassword(params passwordParams) string {
	extendedSeed := strings.Builder{} 
	extendedSeed.WriteString(params.seed)

	targetSize := params.startAt + params.length
	iterationsNedded, _ := calcIterations(params, targetSize)

	extendedSeed.Grow(2*iterationsNedded+1)
	s := extendedSeed.String()

	bucket := []rune{}
	bucketEndsAt := len(params.seed)
	for i := range iterationsNedded {
		bucketEndsAt += i
		if i == 0 {
			bucket = append(bucket, rune(s[0]))
		} else {
			aux := []rune{rune(s[2*i -1]), rune(s[2*i])}
			bucket = append(bucket, aux...)
		}

		if len(s) < 2*iterationsNedded {
			extend := buildString(bucket, i)

			extendedSeed.WriteString(string(extend))
			s = extendedSeed.String()
		}
	}

	answer := buildString(bucket, iterationsNedded -1)
	
	answerStartsAt := bucketEndsAt - len(answer)
	starts := params.startAt - answerStartsAt
	ends := starts + params.length

	return string(answer[starts:ends])
}

func buildString(bucket []rune, iterationsNedded int) []rune {
	bucket_ := slices.Clone(bucket)
	slices.Reverse(bucket_)

	return bucket_[:iterationsNedded +1]
}

func calcIterations(params passwordParams, targetSize int) (int, int) {
	iterationsNedded :=	0
	acc := len(params.seed)
	for ; acc < targetSize; iterationsNedded++ {
		acc += iterationsNedded
	}
	return iterationsNedded, acc
}

type passwordParams struct {
	seed    string
	startAt int
	length  int
}

func getParams(data string) passwordParams {
	lines := strings.Split(data, "\n")

	seed := strings.Fields(lines[0])[1]
	startAt, _ := strconv.Atoi(strings.Fields(lines[1])[2])
	lenght, _ := strconv.Atoi(strings.Fields(lines[2])[2])

	return passwordParams{
		seed:    seed,
		startAt: startAt,
		length:  lenght,
	}
}

func readFile(s string) string {
	file, err := os.ReadFile(s)
	if err != nil {
		panic(err)
	}

	return string(file)
}
