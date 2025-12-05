package main

import (
	"fmt"
	"os"
	"taylorwilhite/aoc/day01"
	"taylorwilhite/aoc/day02"
	"time"
)

type Day func()

func main() {
	start := time.Now()
	if len(os.Args) > 1 {
		var dayFunc = getDay(os.Args[1])
		dayFunc()
	} else {
		fmt.Println("This should run all days")
	}
	end := time.Now()
	elapsed := end.Sub(start)
	fmt.Println("Finished in:", elapsed)
}

func getDay(day string) Day {
	switch day {
	case "1":
		return day01.Solve
	case "2":
		return day02.Solve
	default:
		return func() {
			fmt.Println("No Day Selected")
		}
	}
}
