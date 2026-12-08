package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"f4b1.com/advent-of-code/lib"
)

func readCoords(coordsRaw string) lib.Position {
	coordsSplit := strings.Split(coordsRaw, ",")
	x, _ := strconv.Atoi(coordsSplit[0])
	y, _ := strconv.Atoi(coordsSplit[1])
	return lib.Position{X: x, Y: y}
}

func getOrCreateIndex(loc string, indexes map[string]int) int {
	if val, ok := indexes[loc]; ok {
		return val
	} else {
		val := len(indexes)
		indexes[loc] = val
		return val
	}
}

func readEquation(instruction string, indexes map[string]int) (map[int]float64, float64, float64) {
	equation := make(map[int]float64)
	split := strings.Split(instruction, " ")
	if strings.Contains(instruction, "at") {
		result := readCoords(split[3])
		atIdx := getOrCreateIndex(split[0], indexes)
		equation[atIdx] = 1
		return equation, float64(result.X), float64(result.Y)
	} else if strings.Contains(instruction, "from") {
		d := readCoords(split[2])
		toIdx := getOrCreateIndex(split[0], indexes)
		fromIdx := getOrCreateIndex(split[4], indexes)
		equation[toIdx] = 1
		equation[fromIdx] = -1
		return equation, float64(d.X), float64(d.Y)
	} else if strings.Contains(instruction, "between") {
		midIdx := getOrCreateIndex(split[0], indexes)
		leftIdx := getOrCreateIndex(split[3], indexes)
		rightIdx := getOrCreateIndex(split[5], indexes)
		equation[midIdx] = 2
		equation[leftIdx] = -1
		equation[rightIdx] = -1
		return equation, 0, 0
	} else {
		panic("AHHHHH")
	}
}

func solveGauss(lhs []map[int]float64, rhsX []float64, rhsY []float64, indexes map[string]int) map[int]lib.Position {
	fmt.Println("Before")
	fmt.Println(lhs)
	fmt.Println(rhsX)
	fmt.Println(rhsY)
	pivotRow := 0
	for colIdx := range len(indexes) {
		pivotIdx := -1
		// Find Pivot Row
		for r := pivotRow; r < len(lhs); r++ {
			if lhs[r][colIdx] != 0 {
				pivotIdx = r
				break
			}
		}

		// No Pivot Row with non 0 value found
		if pivotIdx == -1 {
			continue
		}

		// Swap Pivot Row to current Pivot index for staircase
		lhs[pivotRow], lhs[pivotIdx] = lhs[pivotIdx], lhs[pivotRow]
		rhsX[pivotRow], rhsX[pivotIdx] = rhsX[pivotIdx], rhsX[pivotRow]
		rhsY[pivotRow], rhsY[pivotIdx] = rhsY[pivotIdx], rhsY[pivotRow]

		// Calculate for all equations below Pivot Row to get 0
		pivotEquation := lhs[pivotRow]
		for r := pivotRow + 1; r < len(lhs); r++ {
			val := lhs[r][colIdx]
			if val == 0 {
				continue
			}
			factor := val / pivotEquation[colIdx]
			rhsX[r] -= factor * rhsX[pivotRow]
			rhsY[r] -= factor * rhsY[pivotRow]
			for c := range len(indexes) {
				_, exists := lhs[r][c]
				_, pivotExists := pivotEquation[c]
				if exists || pivotExists {
					lhs[r][c] -= factor * pivotEquation[c]
				}
			}
		}
		pivotRow++
	}

	fmt.Println("After")
	fmt.Println(lhs)
	fmt.Println(rhsX)
	fmt.Println(rhsY)

	solvedY := make(map[int]float64)
	solvedX := make(map[int]float64)
	solved := make(map[int]lib.Position)

	for i := len(lhs) - 1; i >= 0; i-- {
		equation := lhs[i]
		pivot := -1
		for c := 0; c < len(indexes); c++ {
			if math.Abs(equation[c]) > 1e-9 {
				pivot = c
				break
			}
		}
		if pivot == -1 {
			continue
		}

		valX := rhsX[i]
		valY := rhsY[i]
		for c := pivot + 1; c < len(indexes); c++ {
			colVal := equation[c]
			if math.Abs(colVal) > 1e-9 {
				valX -= solvedX[c] * colVal
				valY -= solvedY[c] * colVal
			}
		}

		solvedX[pivot] = valX / equation[pivot]
		solvedY[pivot] = valY / equation[pivot]
		solved[pivot] = lib.Position{
			X: int(math.Round(solvedX[pivot])),
			Y: int(math.Round(solvedY[pivot])),
		}
	}

	fmt.Println(solved)
	return solved
}

func main() {
	instructionsRaw := lib.ReadLines("inputs/2026_day7.txt")

	indexes := make(map[string]int)
	lhs := make([]map[int]float64, 0)
	rhsX := make([]float64, 0)
	rhsY := make([]float64, 0)

	for _, i := range instructionsRaw {
		equation, x, y := readEquation(i, indexes)
		rhsX = append(rhsX, x)
		rhsY = append(rhsY, y)
		lhs = append(lhs, equation)
	}

	fmt.Println(indexes)
	solved := solveGauss(lhs, rhsX, rhsY, indexes)
	fmt.Println("SHOVEL:")
	fmt.Println(solved[getOrCreateIndex("SHOVEL", indexes)])
	fmt.Println("X:")
	fmt.Println(solved[getOrCreateIndex("X", indexes)])
}
