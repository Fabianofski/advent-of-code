package main

import (
	"fmt"
	"strings"

	"f4b1.com/advent-of-code/lib"
)

func readGraph(leds []string) map[string][]string {
	graph := make(map[string][]string)
	for _, ledMap := range leds {
		split := strings.Split(ledMap, "-")
		led1 := split[0]
		connectedLeds := strings.Split(split[1], ",")
		for _, led2 := range connectedLeds {
			graph[led1] = append(graph[led1], led2)
			graph[led2] = append(graph[led2], led1)
		}
	}
	return graph
}

func main() {
	leds := lib.ReadLines("inputs/2026_day6.txt")
	graph := readGraph(leds)

	maxDistance := len(graph)
	center := ""
	for startLed := range graph {

		dist := map[string]int{startLed: 0}
		queue := lib.Queue[string]{}
		queue.Enqueue(startLed)

		maxDepth := 0
		for !queue.IsEmpty() {
			led, _ := queue.Dequeue()
			d := dist[led]
			if d > maxDepth {
				maxDepth = d
			}

			for _, nextLed := range graph[led] {
				if _, seen := dist[nextLed]; !seen {
					dist[nextLed] = d + 1
					queue.Enqueue(nextLed)
				}
			}
		}

		if maxDepth <= maxDistance {
			center = startLed
			maxDistance = maxDepth
		}
	}

	fmt.Println("Part1:", center)
	fmt.Println("Part2: ")
}
