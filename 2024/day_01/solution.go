package main

import (
	"advent-of-code-2024/utils"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

func main() {
	s := utils.ReadInput("input.txt")

	listL := make([]int, 0)
	listR := make([]int, 0)

	for s.Scan() {
		line := s.Text()
		splitLine := strings.Split(line, "   ")

		l, err := strconv.Atoi(splitLine[0])
		if err != nil {
			panic(fmt.Errorf("could not convert %s to int: %v", splitLine[0], err))
		}

		r, err := strconv.Atoi(splitLine[1])
		if err != nil {
			panic(fmt.Errorf("could not convert %s to int: %v", splitLine[0], err))
		}

		listL = append(listL, l)
		listR = append(listR, r)
	}

	if len(listL) != len(listR) {
		panic(fmt.Errorf("unable to compare; input lists are not the same length"))
	}

	slices.Sort(listL)
	slices.Sort(listR)

	part1(listL, listR)
	part2(listL, listR)
}

func part1(listL, listR []int) {
	totalDist := 0

	for i := 0; i < len(listL); i++ {
		dist := listL[i] - listR[i]
		if dist < 0 {
			dist = -dist
		}
		totalDist += dist
	}

	fmt.Println("part 1:", totalDist)
}

func part2(listL, listR []int) {
	var simularityScore int
	var indexR int

	var lastLVal int
	var lastScore int

	for i := 0; i < len(listL); i++ {
		if listL[i] == lastLVal {
			simularityScore += lastScore
			continue
		}

		appearances := getRightAppearances(listL[i], indexR, listR, 0)

		lastScore = listL[i] * appearances
		simularityScore += lastScore

		lastLVal = listL[i]
		indexR = indexR + appearances
	}

	fmt.Println("part 2:", simularityScore)
}

func getRightAppearances(l, indexR int, listR []int, counter int) int {
	if indexR >= len(listR) {
		return counter
	}

	r := listR[indexR]

	if l == r {
		counter = getRightAppearances(l, indexR+1, listR, counter)
		return counter + 1
	} else if l > r {
		counter = getRightAppearances(l, indexR+1, listR, counter)
		return counter
	}

	return counter
}
