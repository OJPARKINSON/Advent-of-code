package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	fmt.Println("Part 1: ", part1(readInput("./input1.txt")))

}

type gizmo struct {
	id    int
	count int
}

func part1(rows []string) int {
	count := 0

	for r, row := range rows {
		for c := range len(row) {
			if row[c] != '#' {
				continue
			}

			fmt.Printf("row: %s \n", row)

			for k := 1; r+k < len(rows) && c+k < len(row); k++ {
				fmt.Printf("%c \n", row[c])
				fmt.Printf("%c \n", row[c+k])
				fmt.Printf("%c \n", rows[r+k][c])
				fmt.Printf("%c \n", rows[r+k][c+k])
				if row[c+k] == '#' && rows[r+k][c] == '#' && rows[r+k][c+k] == '#' {
					count++
				}
			}
		}
	}

	return count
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
