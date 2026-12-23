package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	fmt.Println("Part 1: ", part1(readInput("./input1.txt")))
}

var defentions map[string]Point

type rowKind int

const (
	kAt rowKind = iota
	kBetween
	kCalc
)

type Point struct {
	kind  rowKind
	name  string
	start string // startKey
	x     string
	y     string
	from  string // key
	next  []string
}

func parseRow(row string) (Point, error) {
	switch true {
	case strings.Contains(row, "+") || strings.Contains(row, "-"):
		split := strings.Split(strings.Replace(row, "from ", "", 1), " ")

		x, y, ok := strings.Cut(split[len(split)-2], ",")
		if !ok {
			return Point{}, errors.New("failed")
		}

		return Point{
			kind:  kCalc,
			name:  split[0],
			start: split[0],
			x:     x,
			y:     y,
			next:  []string{string(split[len(split)-1])},
		}, nil
	case strings.Contains(row, "between"):
		split := strings.Split(strings.Replace(row, "between ", "", 1), " ")

		return Point{
			kind:  kBetween,
			name:  split[0],
			start: split[0],
			next:  []string{split[len(split)-1], split[len(split)-3]},
		}, nil
	case strings.Contains(row, "at"):
		split := strings.Split(strings.Replace(row, "at ", "", 1), " ")

		x, y, ok := strings.Cut(split[len(split)-1], ",")
		if !ok {
			return Point{}, errors.New("failed")
		}

		return Point{
			kind: kAt,
			name: split[0],
			from: split[0],
			next: []string{x, y},
		}, nil
	default:
		return Point{}, errors.New("failed")
	}
}

func resolve(name string) (x, y int) {
	point := defentions[name]

	switch point.kind {
	case kAt:
		fmt.Println(point)
		x, _ = strconv.Atoi(point.next[0])
		y, _ = strconv.Atoi(point.next[1])
		return x, y
	case kBetween:
		ax, ay := resolve(point.next[0])
		bx, by := resolve(point.next[1])
		return (ax + bx) / 2, (ay + by) / 2
	case kCalc:
		ax, ay := resolve(point.next[0])

		bx, _ := strconv.Atoi(point.x)
		by, _ := strconv.Atoi(point.y)

		return (ax + bx), (ay + by)
	}

	panic("unreachable")

}

func part1(rows []string) string {
	defentions = map[string]Point{}

	for _, row := range rows {
		point, err := parseRow(row)
		if err != nil {
			continue
		}

		defentions[point.name] = point
	}

	fmt.Println(defentions)

	x, y := resolve("SHOVEL")

	fmt.Println(resolve("X"))

	return fmt.Sprintf("%d,%d", x, y)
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
