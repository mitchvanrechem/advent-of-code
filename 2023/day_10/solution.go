package main

import (
	"advent-of-code-2023/utils"
	"advent-of-code-2023/utils/logging"
	"fmt"
)

var logger = logging.NewLogger(false)

func main() {
	lines := utils.ReadInputAsStrings("example_input.txt")
	sketch, startCoord := parseInput(lines)

	solution1 := part1(sketch, startCoord)
	solution2 := part2(sketch, startCoord)

	fmt.Printf("Solution to part 1: %v\n", solution1)
	fmt.Printf("Solution to part 2: %v\n", solution2)
}

type Coord struct {
	x int
	y int
}

type Sketch []Row
type Row []rune

func part1(sketch Sketch, startCoord Coord) int {
	completedLoop := false
	steps := 1

	prevCoord := startCoord
	currCoord := getStartDirection(&sketch, startCoord)

	for !completedLoop {

		nextCoord := traversePipe(sketch[currCoord.y][currCoord.x], prevCoord, currCoord)
		steps++

		if nextCoord != (Coord{}) {
			prevCoord = currCoord
			currCoord = Coord{x: currCoord.x + nextCoord.x, y: currCoord.y + nextCoord.y}
		} else {
			logger.Log(fmt.Sprintf("prevCoord: %v, currCoord: %v, nextCoord: %v, steps: %v", prevCoord, currCoord, nextCoord, steps))
			panic("Invalid coord found")
		}

		if currCoord == startCoord || sketch[currCoord.y][currCoord.x] == 'S' {
			completedLoop = true
		}
	}

	return steps / 2
}

func part2(sketch Sketch, startCoord Coord) int {
	completedLoop := false
	steps := 1

	prevCoord := startCoord
	currCoord := getStartDirection(&sketch, startCoord)

	rows := make([][]Coord, len(sketch))
	rows[currCoord.y] = append(rows[currCoord.y], currCoord)

	for !completedLoop {

		nextCoord := traversePipe(sketch[currCoord.y][currCoord.x], prevCoord, currCoord)
		steps++

		if nextCoord != (Coord{0, 0}) {
			prevCoord = currCoord
			currCoord = Coord{x: currCoord.x + nextCoord.x, y: currCoord.y + nextCoord.y}
		} else {
			logger.Log(fmt.Sprintf("prevCoord: %v, currCoord: %v, nextCoord: %v, steps: %v", prevCoord, currCoord, nextCoord, steps))
			panic("Invalid coord found")
		}

		rows[currCoord.y] = append(rows[currCoord.y], currCoord)

		if currCoord == startCoord || sketch[currCoord.y][currCoord.x] == 'S' {
			completedLoop = true
		}
	}

	for _, row := range rows {
		fmt.Println(row)

		if len(row)%2 == 0 {
			//even
			
		} else {
			//odd
		}
	}

	return steps / 2
}

func parseInput(lines []string) (Sketch, Coord) {
	sketch := make([]Row, len(lines))
	startCoord := Coord{}

	for i, line := range lines {
		row := make(Row, len(line))

		for j, pipe := range line {
			row[j] = pipe

			if pipe == 'S' {
				startCoord = Coord{x: j, y: i}
			}
		}

		sketch[i] = row
	}

	return sketch, startCoord
}

var Directions = struct {
	north Coord
	east  Coord
	south Coord
	west  Coord
}{
	north: Coord{x: 0, y: -1},
	south: Coord{x: 0, y: 1},
	east:  Coord{x: 1, y: 0},
	west:  Coord{x: -1, y: 0},
}

func traversePipe(symbol rune, prevCoord Coord, currCoord Coord) Coord {
	xDiff := (currCoord.x - prevCoord.x)
	yDiff := (currCoord.y - prevCoord.y)

	switch symbol {
	case '|':
		if yDiff == -1 {
			return Directions.north
		} else {
			return Directions.south
		}
	case '-':
		if xDiff == -1 {
			return Directions.west
		} else {
			return Directions.east
		}
	case 'L':
		if xDiff == -1 {
			return Directions.north
		} else {
			return Directions.east
		}
	case 'J':
		if xDiff == 1 {
			return Directions.north
		} else {
			return Directions.west
		}
	case '7':
		if yDiff == -1 {
			return Directions.west
		} else {
			return Directions.south
		}
	case 'F':
		if yDiff == -1 {
			return Directions.east
		} else {
			return Directions.south

		}
	}

	return Coord{}
}

func getStartDirection(sketch *Sketch, startCoord Coord) Coord {

	// neighbourCoordNorth := Coord{x: startCoord.x, y: max(0, startCoord.y-1)}
	// neighbourCoordEast := Coord{x: startCoord.x + 1, y: min(len((*sketch)[0]) - 1)}
	// neighbourCoordSouth := Coord{x: min(len(*sketch)), y: startCoord.y + 1}
	// neighbourCoordWest := Coord{x: max(0, startCoord.x-1), y: startCoord.y}

	// Check pipe north
	if startCoord.y > 0 {
		switch (*sketch)[startCoord.y-1][startCoord.x] {
		case '|':
			fallthrough
		case '7':
			fallthrough
		case 'F':
			return Coord{x: startCoord.x, y: startCoord.y - 1}
		}
	}

	//check pipe east
	if startCoord.x < len((*sketch)[0])-1 {
		switch (*sketch)[startCoord.y][startCoord.x+1] {
		case '-':
			fallthrough
		case '7':
			fallthrough
		case 'J':
			return Coord{x: startCoord.x + 1, y: startCoord.y}
		}
	}

	// check pipe south
	if startCoord.y < len(*sketch)-1 {
		switch (*sketch)[startCoord.y+1][startCoord.x] {
		case '|':
			fallthrough
		case 'L':
			fallthrough
		case 'J':
			return Coord{x: startCoord.x, y: startCoord.y + 1}
		}
	}

	// check pipe west
	if startCoord.x > 0 {
		switch (*sketch)[startCoord.y+1][startCoord.x] {
		case '-':
			fallthrough
		case 'L':
			fallthrough
		case 'F':
			return Coord{x: startCoord.x - 1, y: startCoord.y}
		}
	}

	return Coord{}
}
