package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	fmt.Println("Part 1: ", part1(readInput("./input1.txt")))
}

func part1(rows []string) int {
	total := 0

	for _, barcode := range rows {
		total += minInstructions(barcode)
	}

	return total
}

func minInstructions(barcode string) int {
	n := len(barcode)

	for p := 1; p <= n; p++ {
		fits := true
		slots := make([]byte, p)

		for i := 0; i < len(barcode); i++ {
			code := barcode[i]
			if code == '?' {
				continue
			}
			slot := i % p

			if slots[slot] == 0 {
				slots[slot] = code
			} else if slots[slot] != code {
				fits = false
			}

			_ = slot
		}

		if fits {
			return p
		}
	}

	return n
}

func readInput(path string) []string {
	file, err := os.Open(path)
	if err != nil {
		panic("failed to open input")
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var mapRows []string

	for scanner.Scan() {
		mapRows = append(mapRows, scanner.Text())
		if err != nil {
			fmt.Println("failed to parse", scanner.Text())
		}

	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	return mapRows
}
