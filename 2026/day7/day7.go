package main

import (
	"fmt"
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

func findLocation(instructions map[string]string, target string) lib.Position {
	locations := make(map[string]lib.Position)
	stack := lib.Stack[string]{}
	stack.Push(target)

	for !stack.IsEmpty() {
		loc, _ := stack.Peek()
		instruction := instructions[loc]
		split := strings.Split(instruction, " ")

		if strings.Contains(instruction, "at") {
			locations[loc] = readCoords(split[len(split)-1])
			stack.Pop()
		} else if strings.Contains(instruction, "from") {
			from := split[len(split)-1]
			if fromLoc, visited := locations[from]; visited {
				d := readCoords(split[len(split)-3])
				locations[loc] = lib.Position{X: fromLoc.X + d.X, Y: fromLoc.Y + d.Y}
				stack.Pop()
			} else {
				stack.Push(from)
			}
		} else if strings.Contains(instruction, "between") {
			between1 := split[len(split)-3]
			between2 := split[len(split)-1]
			betweenLoc1, visited1 := locations[between1]
			betweenLoc2, visited2 := locations[between2]
			if !visited1 {
				stack.Push(between1)
			}
			if !visited2 {
				stack.Push(between2)
			}
			if visited1 && visited2 {
				d := lib.Position{X: betweenLoc1.X - betweenLoc2.X, Y: betweenLoc1.Y - betweenLoc2.Y}
				locations[loc] = lib.Position{X: betweenLoc1.X - d.X/2, Y: betweenLoc1.Y - d.Y/2}
				stack.Pop()
			}
		}
	}

	return locations[target]
}

func main() {
	instructionsRaw := lib.ReadLines("inputs/2026_day7.txt")
	instructions := make(map[string]string)

	for _, i := range instructionsRaw {
		split := strings.Split(i, " ")
		instructions[split[0]] = strings.Join(split[1:], " ")
	}

	fmt.Println("Part 1:")
	shovelLoc := findLocation(instructions, "SHOVEL")
	fmt.Println(shovelLoc.X, shovelLoc.Y)

	fmt.Println("Part 2:")
	xLoc := findLocation(instructions, "X")
	fmt.Println(xLoc.X, xLoc.Y)
}
