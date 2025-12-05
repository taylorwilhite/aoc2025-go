package day01

import (
	"fmt"
	"taylorwilhite/aoc/utils"
	"testing"
)

func TestSolvePt1(t *testing.T) {
	fmt.Println("testing day 1 pt 1")
	lines := utils.GetInputLines("test.txt")
	ans := SolvePt1(lines)
	if ans != 3 {
		t.Errorf("Expected 3 but got %d", ans)
	}
}

func TestSolvePt2(t *testing.T) {
	lines := utils.GetInputLines("test.txt")
	ans := SolvePt2(lines)
	if ans != 6 {
		t.Errorf("Expected 6 but got %d", ans)
	}
}
