package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path"
	"strings"
	"time"

	"github.com/steveiliop56/aoc2026/days/day01"
	"github.com/steveiliop56/aoc2026/days/day02"
	"github.com/steveiliop56/aoc2026/days/day03"
	"github.com/steveiliop56/aoc2026/days/day04"
	"github.com/steveiliop56/aoc2026/days/day05"
	"github.com/steveiliop56/aoc2026/shared"
)

var days = []shared.Day{
	&day01.Day01{},
	&day02.Day02{},
	&day03.Day03{},
	&day04.Day04{},
	&day05.Day05{},
}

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
		log.Fatalf("Day %02d not implemented yet", *dayToSolve)
	}

	log.Printf("Solving day %02d part %02d", *dayToSolve, *partsToSolve)

	dayInputFile := fmt.Sprintf("day_%02d.txt", *dayToSolve)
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

	tStart := time.Now()

	switch *partsToSolve {
	case 1:
		result, err = day.Part1(input)
	case 2:
		result, err = day.Part2(input)
	default:
		log.Fatalf("Invalid part %02d", *partsToSolve)
	}

	tEnd := time.Now()
	t := tEnd.Sub(tStart)

	if err != nil {
		log.Fatalf("Failed to solve day %02d part %02d (after %s): %v", *dayToSolve, *partsToSolve, t, err)
	}

	log.Fatalf("The result for day %02d part %02d is (after %s): %d", *dayToSolve, *partsToSolve, t, result)
}
