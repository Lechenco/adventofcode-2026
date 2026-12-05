package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"time"
)

func main() {
	inputFile := flag.String("i", "./example_input.txt", "Path to input file")
	join := flag.Bool("join", false, "Join all file lines")
	flag.Parse()

	barcodes := readBarcodesFrom(*inputFile)
	
	if *join {
		barcodes = []string{ strings.Join(barcodes, "") }
	}

	start := time.Now()
	
	var instructions int
	for _, bc := range barcodes {
		bcSanitized := strings.TrimRight(bc, "?")

		barcode := []rune(bcSanitized)

		if len(barcode) == 0 {
			instructions++
		}
		for k := range barcode {
			aux := barcode[:k+1]

			if checkOriginal(bc, string(aux)) {
				instructions += len(aux)
				break
			}
		}
	}

	elapsed := time.Since(start)
	fmt.Println("Number of instructions", instructions)
	fmt.Println("Execution time", elapsed)
}

func checkOriginal(original, bcMin string) bool {
	minRunes := []rune(bcMin)
	
	if len(minRunes) == 0 { return true }

	for i, r := range original {
		aux := minRunes[i % len(minRunes)]
		if r != '?' && r != aux && aux != '?' {
			return false
		} 
		if aux == '?' {
			minRunes[i % len(minRunes)] = r
		}
	}
	return true
}

func readBarcodesFrom(f string) []string {
	file, err := os.ReadFile(f)
	if err != nil {
		panic(err)
	}
	data := string(file)

	return strings.Split(strings.Trim(data, "\n"), "\n")
}

