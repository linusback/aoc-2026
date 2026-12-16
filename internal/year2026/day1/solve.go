package day1

import (
	"fmt"
	"log"
	"slices"

	"github.com/linusback/aoc-2026/pkg/util"
)

const (
	exampleFile = "./internal/year2026/day1/example.txt"
	inputFile   = "./internal/year2026/day1/input.txt"
)

func Solve() (solution1, solution2 string, err error) {
	return solve(inputFile)
}

type Tuple struct {
	Number uint16
	Freq   uint
}

func NewTuple(n uint16) (t *Tuple) {
	t = new(Tuple)
	t.Number = n
	t.Freq = 1
	return
}

func (t *Tuple) String() string {
	return fmt.Sprintf("%+v", *t)
}

func solve(filename string) (solution1, solution2 string, err error) {
	log.Println("welcome to day 1 of advent of code")
	numberMap := make(map[uint16]*Tuple, 0)
	arr := make([]*Tuple, 0)
	err = util.DoEachRowFile(filename, func(row []byte, nr int) error {
		if len(row) == 0 {
			return nil
		}
		u := util.ParseUint[uint16](row)
		if val, ok := numberMap[u]; ok {
			val.Freq++
		} else {
			t := NewTuple(u)
			numberMap[u] = t
			arr = append(arr, t)
		}
		// log.Printf("number %d: %d\n", nr, u)
		return nil
	})
	slices.SortFunc(arr, func(a, b *Tuple) int {
		return int(b.Freq - a.Freq)
	})
	last := len(arr) - 1
	sol1 := uint(arr[0].Number) * uint(arr[1].Number) * uint(arr[2].Number)
	sol2 := uint(arr[last].Number) * uint(arr[last-1].Number) * uint(arr[last-2].Number)
	// log.Printf("%v", numberMap)
	// log.Printf("%v", arr)
	log.Printf("part 1: %v", sol1)
	log.Printf("part 2: %v", sol2)
	return fmt.Sprintf("%d", sol1), fmt.Sprintf("%d", sol2), err
}
