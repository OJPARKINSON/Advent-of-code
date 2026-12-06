package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	input := readInput("./input1.txt")

	fmt.Println("Part 1: ", part1(input))

}

const pattern = "roygbv"

func part1(program string) int {
	cur, total := 0, 0
	for i := 0; i < len(program); i++ {
		for {
			fmt.Println((cur+1)%len(pattern), cur+1, len(pattern))
			cur = (cur + 1) % len(pattern)
			total++
			if pattern[cur] == program[i] {
				break
			}
		}
	}

	return total
}

func readInput(inputPath string) string {
	file, err := os.Open(inputPath)
	if err != nil {
		panic("failed to open input")
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var path string

	for scanner.Scan() {
		path = scanner.Text()

	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	return path
}
