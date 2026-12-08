package main

import (
	"fmt"
	"strconv"
	"strings"

	"f4b1.com/advent-of-code/lib"
)

func getStep(startSeed string, position int) (int, int) {
	step := 1
	curPos := len(startSeed)
	for step = 1; curPos < position; step++ {
		curPos += step
	}
	step -= 1
	return step, step - (curPos - position)
}

func calcLetter(startSeed string, position int) rune {
	if position < len(startSeed) {
		return rune(startSeed[position])
	}

	curPos := position
	for curPos > len(startSeed) {
		step, offset := getStep(startSeed, curPos)
		curPos = step + step - offset
	}
	return rune(startSeed[curPos-1])
}

func getPassword(startSeed string, start int, length int) string {
	password := ""
	for i := range length {
		password += string(calcLetter(startSeed, start+i))
	}
	return password
}

func main() {
	lines := lib.ReadLines("inputs/2026_day8.txt")
	seed := strings.Split(lines[0], " ")[1]
	start, _ := strconv.Atoi(strings.Split(lines[1], " ")[2])
	length, _ := strconv.Atoi(strings.Split(lines[2], " ")[2])

	fmt.Println("Part1:")
	fmt.Println(getPassword(seed, start, length))

	fmt.Println("Part2:")
	offset := 100000000000000
	fmt.Println(getPassword(seed, start+offset, length))
}
