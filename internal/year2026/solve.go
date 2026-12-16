package year2026

import (
	"github.com/linusback/aoc-2026/internal/year2026/day2"
	"github.com/linusback/aoc-2026/pkg/errorsx"
)

const year = "2026"

func Solve(day string) (solution1, solution2 string, err error) {
	switch day {
	case "2":
		return day2.Solve()
	default:
		err = errorsx.NewSolverError(year, day, errorsx.ErrDayNotCreated)
		return
	}
}
