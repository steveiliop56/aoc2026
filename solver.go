package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path"
	"strings"

	"github.com/steveiliop56/aoc2026/shared"
)

var days []shared.Day

func main() {
	samplesDir := flag.String("samples-dir", "samples", "Path to samples")
	inputsDir := flag.String("inputs-dir", "inputs", "Path to inputs")
	useSamples := flag.Bool("use-samples", false, "Use samples")
	partsToSolve := flag.Int("part", 1, "Part to solve")
	dayToSolve := flag.Int("day", 1, "Day to solve")
	flag.Parse()

	if *dayToSolve < 1 || *dayToSolve > 12 {
		log.Fatal("Day must be between 1 and 25")
	}

	if *partsToSolve < 1 || *partsToSolve > 2 {
		log.Fatal("Part must be between 1 and 2")
	}

	if *dayToSolve > len(days) {
		log.Fatalf("Day %d not implemented yet", *dayToSolve)
	}

	log.Printf("Solving day %d part %d", *dayToSolve, *partsToSolve)

	dayInputFile := fmt.Sprintf("day_%d_part_%d.txt", *dayToSolve, *partsToSolve)
	dayInputPath := path.Join(*inputsDir, dayInputFile)

	if *useSamples {
		dayInputPath = path.Join(*samplesDir, dayInputFile)
	}

	file, err := os.ReadFile(dayInputPath)

	if err != nil {
		log.Fatalf("Failed to read file: %v", err)
	}

	input := strings.Split(string(file), "\n")
	day := days[*dayToSolve-1]

	var result int

	switch *partsToSolve {
	case 1:
		result, err = day.Part1(input)
	case 2:
		result, err = day.Part2(input)
	default:
		log.Fatalf("Invalid part %d", *partsToSolve)
	}

	if err != nil {
		log.Fatalf("Failed to solve day %d part %d: %v", *dayToSolve, *partsToSolve, err)
	}

	log.Fatalf("The result for day %d part %d is %d", *dayToSolve, *partsToSolve, result)
}
