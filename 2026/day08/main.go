package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Input struct {
	Seed   string
	Start  int
	Length int
}

func main() {
	fmt.Println("Part 1: ", part1(readInput("./input1.txt")))
}

func reverse(str string) (result string) {
	for _, v := range str {
		result = string(v) + result
	}
	return
}

func part1(rows []string) string {
	start, err := strconv.Atoi(strings.Split(rows[1], " ")[2])
	length, err := strconv.Atoi(strings.Split(rows[2], " ")[2])

	if err != nil {
		panic(err)
	}

	input := Input{
		Seed:   strings.Split(rows[0], " ")[1],
		Start:  start,
		Length: length,
	}

	var curSeed strings.Builder

	step := 1
	curSeed.WriteString(input.Seed)
	for n := len(input.Seed); n <= (input.Length + input.Start); {
		curSeed.WriteString(reverse(curSeed.String()[step-1 : (step-1)+step]))

		n += len(curSeed.String()[step : step+step])
		step++
	}
	return curSeed.String()[input.Start-1 : input.Start-1+input.Length]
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
