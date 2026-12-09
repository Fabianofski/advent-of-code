package main

import (
	"fmt"

	"f4b1.com/advent-of-code/lib"
)

func getState(grid [][]rune, pos lib.Position, offset lib.Position) int {
	Y := pos.Y + offset.Y
	X := pos.X + offset.X
	if Y >= len(grid) || Y < 0 || X >= len(grid[Y]) || X < 0 {
		return 2 // blocked
	}

	char := grid[Y][X]
	if char == '#' {
		return 2 // blocked
	} else if char == '.' {
		return 0 // unknown
	} else if char == '7' && (offset.X == 1 || offset.Y == -1) {
		return 1 // connected
	} else if char == 'J' && (offset.X == 1 || offset.Y == 1) {
		return 1 // connected
	} else if char == 'L' && (offset.X == -1 || offset.Y == 1) {
		return 1 // connected
	} else if char == 'F' && (offset.X == -1 || offset.Y == -1) {
		return 1 // connected
	} else if char == '-' && offset.X != 0 {
		return 1 // connected
	} else if char == '|' && offset.Y != 0 {
		return 1 // connected
	} else {
		return 2 // blocked
	}
}

func printGrid(grid [][]rune) {
	for _, row := range grid {
		for _, trace := range row {
			fmt.Print(string(trace))
		}
		fmt.Println()
	}
}

func calcCost(trace rune, colIdx int, rowIdx int) int {
	costMap := map[rune]int{
		'|': 2,
		'-': 3,
		'F': 5,
		'7': 7,
		'L': 11,
		'J': 13,
		'#': 0,
	}
	return costMap[trace] * (1 + colIdx*1000 + rowIdx)
}

func main() {
	grid := lib.ReadGrid("inputs/2026_day9.txt")

	cost := 0
	for {
		newCost := 0
		// fmt.Println("Step")
		// printGrid(grid)
		for rowIdx, row := range grid {
			for colIdx, trace := range row {
				if trace != '.' {
					newCost += calcCost(trace, colIdx, rowIdx)
					continue
				}

				pos := lib.Position{X: colIdx, Y: rowIdx}
				up := getState(grid, pos, lib.Position{X: 0, Y: -1})
				down := getState(grid, pos, lib.Position{X: 0, Y: 1})
				right := getState(grid, pos, lib.Position{X: 1, Y: 0})
				left := getState(grid, pos, lib.Position{X: -1, Y: 0})
				// 0 = unknown
				// 1 = connected
				// 2 = blocked
				newTrace := '.'
				if (up == 1 && down == 1) || (left == 2 && right == 2) {
					newTrace = '|'
				} else if (left == 1 && right == 1) || (up == 2 && down == 2) {
					newTrace = '-'
				} else if (up == 1 && right == 1) || (left == 2 && down == 2) {
					newTrace = 'L'
				} else if (down == 1 && left == 1) || (up == 2 && right == 2) {
					newTrace = '7'
				} else if (down == 1 && right == 1) || (up == 2 && left == 2) {
					newTrace = 'F'
				} else if (up == 1 && left == 1) || (down == 2 && right == 2) {
					newTrace = 'J'
				} else {
					continue
				}
				grid[rowIdx][colIdx] = newTrace
				cost += calcCost(newTrace, colIdx, rowIdx)
			}
		}

		if newCost == cost {
			cost = newCost
			break
		}
		cost = newCost
	}

	fmt.Println("Part1:", cost)
}
