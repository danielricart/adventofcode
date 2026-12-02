package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
)

func main() {

	var freqlist = make(map[int]int)

	myFile, err := os.Open("./2026/day01/input.txt")
	if err != nil {
		log.Fatalf("impossible to open file: %s", err)
	}

	scanner := bufio.NewScanner(myFile)
	line := 0
	for scanner.Scan() {
		fmt.Printf("line: %d | Contents: %q \n", line, scanner.Text())
		line++
		value, err := strconv.Atoi(scanner.Text())
		if err != nil {
			log.Fatalf("impossible to convert to int: %s", err)
		}
		freqlist[value]++
	}
	err = scanner.Err()
	if err != nil {
		log.Fatalf("scanner encountered an err: %s", err)
	}

	top1, top2, top3 := 0, 0, 0
	top1Value, top2Value, top3Value := 0, 0, 0

	bottom1, bottom2, bottom3 := 0, 0, 0
	bottom1Value, bottom2Value, bottom3Value := 0, 0, 0

	for k, v := range freqlist {
		fmt.Printf("Value: %d | Frequency: %d \n", k, v)
		if v >= top1Value {
			top3 = top2
			top2 = top1
			top1 = k

			top3Value = top2Value
			top2Value = top1Value
			top1Value = v

		} else if v >= top2Value && v < top1Value {
			top3 = top2
			top2 = k

			top3Value = top2Value
			top2Value = v

		} else if v >= top3Value && v < top2Value {
			top3 = k
			top3Value = v
		}

		if v <= bottom1Value || bottom1Value == 0 {
			bottom3 = bottom2
			bottom2 = bottom1
			bottom1 = k

			bottom3Value = bottom2Value
			bottom2Value = bottom1Value
			bottom1Value = v

		} else if v <= bottom2Value && v > bottom1Value {
			bottom3 = bottom2
			bottom2 = k

			bottom3Value = bottom2Value
			bottom2Value = v

		} else if v <= bottom3Value && v > bottom2Value {
			bottom3 = k
			bottom3Value = v
		}

	}

	fmt.Printf("Top 1: %d | Top 2: %d | Top 3: %d \n", top1, top2, top3)
	fmt.Printf("part 1: gizmos count: %d\n", top1*top2*top3)

	fmt.Printf("Bottom 1: %d | Bottom 2: %d | Bottom 3: %d \n", bottom1, bottom2, bottom3)
	fmt.Printf("part 2: gizmos count: %d\n", bottom1*bottom2*bottom3)
}
