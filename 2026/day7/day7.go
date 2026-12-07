package main

import (
	"fmt"
	"slices"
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

func calcLocation(target string, instruction string, locations map[string]lib.Position, stack *lib.Stack[string]) {
	split := strings.Split(instruction, " ")

	if strings.Contains(instruction, "at") {
		locations[target] = readCoords(split[len(split)-1])
		stack.Pop()
	} else if strings.Contains(instruction, "from") {
		from := split[len(split)-1]
		d := readCoords(split[len(split)-3])
		if fromLoc, visited := locations[from]; visited {
			locations[target] = lib.Position{X: fromLoc.X + d.X, Y: fromLoc.Y + d.Y}
			stack.Pop()
		} else if toLoc, visited := locations[target]; visited {
			locations[from] = lib.Position{X: toLoc.X - d.X, Y: toLoc.Y - d.Y}
			stack.Pop()
		} else {
			if !stack.Contains(from) {
				stack.Push(from)
			} else if !stack.Contains(target) {
				stack.Push(target)
			}
		}
	} else if strings.Contains(instruction, "between") {
		between1 := split[len(split)-3]
		between2 := split[len(split)-1]
		cLoc, cKnown := locations[target]
		betweenLoc1, known1 := locations[between1]
		betweenLoc2, known2 := locations[between2]
		if known1 && known2 {
			d := lib.Position{X: betweenLoc1.X - betweenLoc2.X, Y: betweenLoc1.Y - betweenLoc2.Y}
			locations[target] = lib.Position{X: betweenLoc1.X - d.X/2, Y: betweenLoc1.Y - d.Y/2}
			stack.Pop()
		} else if known1 && cKnown {
			d := lib.Position{X: cLoc.X - betweenLoc1.X, Y: cLoc.Y - betweenLoc1.Y}
			locations[between2] = lib.Position{X: betweenLoc1.X - d.X, Y: betweenLoc1.Y - d.Y}
			stack.Pop()
		} else if known2 && cKnown {
			d := lib.Position{X: betweenLoc1.X - betweenLoc2.X, Y: betweenLoc1.Y - betweenLoc2.Y}
			locations[between1] = lib.Position{X: betweenLoc1.X - d.X, Y: betweenLoc1.Y - d.Y}
			stack.Pop()
		} else {
			if !known1 && !stack.Contains(between1) {
				stack.Push(between1)
			}
			if !known2 && !stack.Contains(between2) {
				stack.Push(between2)
			}
			if !cKnown && !stack.Contains(target) {
				stack.Push(target)
			}
		}
	}
}

func findLocation(instructionMap map[string][]string, target string, reverse bool) lib.Position {
	locations := make(map[string]lib.Position)
	stack := lib.Stack[string]{}
	stack.Push(target)

	step := 0
	for !stack.IsEmpty() {
		step++
		if step == 10 {
			break
		}
		fmt.Println(stack)
		c, _ := stack.Peek()
		instructions, available := instructionMap[c]
		if !available {
			for point, is := range instructionMap {
				for _, i := range is {
					iSplit := strings.Split(i, " ")
					if slices.Contains(iSplit, c) {
						fmt.Println(c, "->", point, i)
						calcLocation(point, i, locations, &stack)
					}
				}
			}
		} else {
			for _, instruction := range instructions {
				calcLocation(c, instruction, locations, &stack)
			}
		}
	}

	return locations[target]
}

func main() {
	instructionsRaw := lib.ReadLines("inputs/2026_day7.txt")
	instructions := make(map[string][]string)

	for _, i := range instructionsRaw {
		split := strings.Split(i, " ")
		instructions[split[0]] = append(instructions[split[0]], strings.Join(split[1:], " "))
	}

	fmt.Println("Part 1:")
	shovelLoc := findLocation(instructions, "SHOVEL", false)
	fmt.Println(shovelLoc.X, shovelLoc.Y)

	fmt.Println("Part 2:")
	xLoc := findLocation(instructions, "X", true)
	fmt.Println(xLoc.X, xLoc.Y)
}
