package day3

import (
	"log"
	"strconv"

	"github.com/linusback/aoc-2026/pkg/util"
	"github.com/linusback/aoc-2026/pkg/util/position"
)

const inputFile = "./internal/year2026/day3/input.txt"

var examples = [...]string{
	"./internal/year2026/day3/example1.0.txt",
	"./internal/year2026/day3/example1.1.txt",
	"./internal/year2026/day3/example1.2.txt",
	"./internal/year2026/day3/example1.3.txt",

	"./internal/year2026/day3/example2.txt",
	"./internal/year2026/day3/example5.txt",
	"./internal/year2026/day3/example30.txt",
}

func Solve() (solution1, solution2 string, err error) {
	log.Println("welcome to day 3 of advent of code")
	for _, f := range examples {
		solution1, solution2, err = solve(f)
		if err != nil {
			return
		}
	}
	return solve(inputFile)
}

const right position.Pos32 = 1
const down position.Pos32 = 1 << 8

type squareMap = util.PositionMap[position.Pos32, position.Pos32, byte]

func solve(filename string) (solution1, solution2 string, err error) {
	var posMap squareMap
	posMap, err = util.ToMapOfPositionsByte[position.Pos32](filename)
	if err != nil {
		return
	}

	// log.Println(posMap)
	maxPos := posMap.MaxPos
	curr := position.New32(0, 0)
	squares := 0
	for ; curr.Y() <= maxPos.Y(); curr.AddSelf(down) {
		for ; curr.X() <= maxPos.X(); curr.AddSelf(right) {
			if posMap.Map[curr] == '#' {
				squares += findAllSquares(posMap, curr)
			}
			// log.Printf("%v: %c\n", curr, posMap.Map[curr])
		}
		curr.SetX(0)
	}
	log.Printf("found %d squares\n", squares)

	return strconv.Itoa(squares), solution2, err
}

func findAllSquares(posMap squareMap, start position.Pos32) (squares int) {

	for offset := uint32(1); start.X()+offset <= posMap.MaxPos.X(); offset++ {
		candidate := start.AddCoordinates(0, offset)
		if !containsSquare(posMap, candidate) {
			continue
		}
		candidate = start.AddCoordinates(offset, 0)
		if !containsSquare(posMap, candidate) {
			continue
		}
		candidate = start.AddCoordinates(offset, offset)
		if !containsSquare(posMap, candidate) {
			continue
		}
		squares++
	}
	return
}

func containsSquare(posMap squareMap, pos position.Pos32) bool {
	return posMap.HasInside(pos) && posMap.Map[pos] == '#'
}
