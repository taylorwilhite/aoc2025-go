package day01

import (
	"fmt"
	"strconv"
	"taylorwilhite/aoc/utils"
)

func Solve() {
	lines := utils.GetInputLines("day01/input.txt")
	first := SolvePt1(lines)
	fmt.Println("Part One:", first)
	second := SolvePt2(lines)
	fmt.Println("Part Two:", second)
}

func SolvePt1(lines []string) int {
	dial := 50
	zeroes := 0

	for _, line := range lines {
		dir := line[0]
		clicks, _ := strconv.Atoi(line[1:])
		switch dir {
		case 'L':
			dial = (dial - clicks) % 100
		case 'R':
			dial = (dial + clicks) % 100
		}
		if dial == 0 {
			zeroes++
		}
	}

	return zeroes
}

func SolvePt2(lines []string) int {
	dial := 50
	zeroes := 0

	for _, line := range lines {
		dir := line[0]
		clicks, _ := strconv.Atoi(line[1:])

		switch dir {
		case 'L':
			zeroes += (clicks / 100)
			if dial != 0 && (clicks%100) >= dial {
				zeroes++
			}
			dial = (dial - clicks) % 100
			if dial < 0 {
				dial += 100
			}
		case 'R':
			dial += clicks
			zeroes += (dial / 100)
			dial = dial % 100
		}
	}

	return zeroes
}
