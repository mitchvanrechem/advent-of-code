package main

import (
	"advent-of-code-2023/utils"
	"fmt"
	"regexp"
	"strings"
)

func main() {
	lines := utils.ReadInputAsStrings("input.txt")
	directions, network := parseInput(lines)

	solution1 := part1(directions, network)
	solution2 := part2(directions, network)

	fmt.Printf("Solution to part 1: %v\n", solution1)
	fmt.Printf("Solution to part 2: %v\n", solution2)
}

type Node string
type Network map[Node][2]Node

func part1(directions string, network Network) int {
	destReached := false
	steps := 0

	fmt.Println(directions)
	currNode := Node("AAA")

	for !destReached {
		for _, direction := range directions {
			if direction == 'L' {
				currNode = network[currNode][0]
			} else if direction == 'R' {
				currNode = network[currNode][1]
			}

			steps++

			if currNode == Node("ZZZ") {
				destReached = true
				break
			}

		}
	}

	return steps
}

func part2(directions string, network Network) int {
	destReached := false
	steps := 0

	startExp := regexp.MustCompile("..A")
	destExp := regexp.MustCompile("..Z")

	currNodes := []Node{}

	for key := range network {
		if startExp.MatchString(string(key)) {
			currNodes = append(currNodes, key)
		}
	}

	currNodesCopy := []Node{}
	currNodesCopy = append(currNodesCopy, currNodes...)

	cycles := []int{}

	for !destReached {

		for _, direction := range directions {
			// synced := true
			steps++

			for i := range currNodes {
				if direction == 'L' {
					currNodes[i] = network[currNodes[i]][0]
				} else if direction == 'R' {
					currNodes[i] = network[currNodes[i]][1]
				}

				if destExp.MatchString(string(currNodes[i])) {
					if steps%len(directions) == 0 {
						cycles = append(cycles, steps)
					}
				}
			}

			if len(cycles) == len(currNodesCopy) {
				destReached = true
				fmt.Println("steps", steps)
			}
		}
	}

	return utils.LCM(cycles[0], cycles[1], cycles...)
}

func parseInput(lines []string) (string, Network) {
	directions := lines[0]
	lines = lines[2:]

	network := make(Network, len(lines))

	for _, line := range lines {
		splitLine := strings.Split(line, " = ")
		node := Node(splitLine[0])

		branches := strings.Split(splitLine[1], ", ")

		leftNode := Node(strings.TrimLeft(branches[0], "("))
		rightNode := Node(strings.TrimRight(branches[1], ")"))

		network[node] = [2]Node{leftNode, rightNode}
	}

	return directions, network
}
