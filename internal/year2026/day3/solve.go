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
	"./internal/year2026/day3/example1.4.txt",

	"./internal/year2026/day3/example2.txt",
	"./internal/year2026/day3/example5.txt",
	"./internal/year2026/day3/example7.txt",
	"./internal/year2026/day3/example30.txt",
	"./internal/year2026/day3/example196.txt",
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

	// log.Println(posMap.MapString())
	maxPos := posMap.MaxPos
	curr := position.New32(0, 0)
	squares := 0
	squares2 := 0
	for ; curr.Y() <= maxPos.Y(); curr.AddSelf(down) {
		for ; curr.X() <= maxPos.X(); curr.AddSelf(right) {
			if posMap.Map[curr] == '#' {
				s1, s2 := findAllSquares(posMap, curr)
				squares += s1
				squares2 += s2
			}
			// log.Printf("%v: %c\n", curr, posMap.Map[curr])
		}
		curr.SetX(0)
	}
	// log.Printf("found %d squares, and %d rotated squares\n", squares, squares2)

	return strconv.Itoa(squares), strconv.Itoa(squares2), err
}

func findAllSquares(posMap squareMap, start position.Pos32) (squares, squares2 int) {

	for offset := uint32(1); start.X()+offset <= posMap.MaxPos.X(); offset++ {
		candidate1 := start.AddCoordinates(0, offset)
		candidate2 := start.AddCoordinates(offset, 0)
		candidate3 := start.AddCoordinates(offset, offset)
		if containsSquare(posMap, candidate1) &&
			containsSquare(posMap, candidate2) &&
			containsSquare(posMap, candidate3) {
			squares++
			squares2++
		}
		for rotate := uint32(1); start.Y()+rotate <= posMap.MaxPos.Y(); rotate++ {
			candidate := start.AddCoordinates(rotate, offset)
			if !containsSquare(posMap, candidate) {
				continue
			}
			candidate = start.AddCoordinates(offset, 0-rotate)
			if !containsSquare(posMap, candidate) {
				continue
			}
			candidate = start.AddCoordinates(offset+rotate, offset-rotate)
			if !containsSquare(posMap, candidate) {
				continue
			}
			squares2++
		}
	}
	return
}

func containsSquare(posMap squareMap, pos position.Pos32) bool {
	return posMap.HasInside(pos) && posMap.Map[pos] == '#'
}
