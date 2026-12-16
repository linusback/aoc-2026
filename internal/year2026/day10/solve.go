package day10

import (
	"log"
	"os"
)

const (
	exampleFile = "./internal/year2026/day10/example.txt"
	inputFile   = "./internal/year2026/day10/input.txt"
)

func Solve() (solution1, solution2 string, err error) {
	return solve(exampleFile)
}

func solve(filename string) (solution1, solution2 string, err error) {
	log.Println("welcome to day 10 of advent of code")
	b, err := os.ReadFile(filename)
	if err != nil {
		return "", "", err
	}
	log.Println(string(b))
	return solution1, solution2, err
}
