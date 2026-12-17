package day2

import (
	"fmt"
	"log"
	"os"
)

const (
	exampleFile = "./internal/year2026/day2/example.txt"
	inputFile   = "./internal/year2026/day2/input.txt"
)

func Solve() (solution1, solution2 string, err error) {
	return solve(inputFile )
}

// *red* (`r`), *orange* (`o`), *yellow* (`y`), *green* (`g`), *blue* (`b`), and *violet* (`v`)
var pattern = [6]byte{0: 'r', 1: 'o', 2: 'y', 3: 'g', 4: 'b', 5: 'v'}

func Next(curr uint, search byte) (pos, steps uint) {
	for steps = 1; steps < 7; steps++ {
		if pattern[(curr+steps)%6] == search {
			break
		}
	}
	return (curr + steps) % 6, steps
}

func solve(filename string) (solution1, solution2 string, err error) {
	log.Println("welcome to day 2 of advent of code")
	b, err := os.ReadFile(filename)
	if err != nil {
		return "", "", err
	}
	var counter = [255]byte{'r': 0, 'o': 0, 'y': 0, 'g': 0, 'b': 0, 'v': 0}
	var curr, step, steps uint
	for _, p := range b {
		curr, step = Next(curr, p)
		steps += step
		counter[p]++
		// log.Printf("found %c in %d steps (%d steps in total)", p, step, steps)
	}
	newPatter := make([]byte, 0, len(b))
	for i := range 6 {
		ch := pattern[(6 - i) % 6]
		for range counter[ch] {
			newPatter = append(newPatter, ch)
		}		
		// log.Printf("%c patternis: %s", ch,newPatter)
	}
	// log.Printf("pattern: %s", newPatter)
	var curr2, step2, steps2 uint
	for _, p := range newPatter {
		curr2, step2 = Next(curr2, p)
		steps2 += step2
	}
	return fmt.Sprintf("%d", steps), fmt.Sprintf("%d", steps2), err
}
