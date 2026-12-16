package internal

import (
    "github.com/linusback/aoc-2026/internal/year2026"
	"github.com/linusback/aoc-2026/pkg/errorsx"
)

func Solve(year, day string) (solution1, solution2 string, err error) {
	switch year {
	case "2026":
		return year2026.Solve(day)
	default:
		err = errorsx.NewSolverError(year, day, errorsx.ErrYearNotCreated)
		return
	}
}
