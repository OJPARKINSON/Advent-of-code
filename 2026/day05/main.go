package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	fmt.Println("Part 1: ", part1(readInput("./input1.txt")))
}

func part1(rows []string) int {
	var buttons []button
	for _, tok := range strings.Fields(rows[0]) {
		b, err := parseButton(tok)
		if err != nil {
			panic(err)
		}
		buttons = append(buttons, b)
	}

	return sumReachable(buttons, 3)
}

type kind int

const (
	kAppend kind = iota
	kMul
	kDiv
	kReplace
	kOct
	kBksp
)

type button struct {
	kind kind
	n    int
	from string
	to   string
}

func parseButton(tok string) (button, error) {
	var kind kind
	var n int
	var from string
	var to string

	tok = strings.ReplaceAll(tok, "[", "")
	tok = strings.ReplaceAll(tok, "]", "")

	switch true {
	case strings.HasPrefix(tok, "*"):
		kind = kMul
		to = tok[1:]
	case strings.HasPrefix(tok, "/"):
		kind = kDiv
		to = tok[1:]
	case strings.Contains(tok, "->"):
		kind = kReplace
		to = tok[3:]
		from = tok[:1]
	case tok == "bksp":
		kind = kBksp
	case tok == "oct":
		kind = kOct
	default:
		kind = kAppend
		to = tok
	}

	return button{
		kind: kind,
		n:    n,
		from: from,
		to:   to,
	}, nil
}

func press(value int, b button) int {
	switch b.kind {
	case kOct:
		if val, err := strconv.Atoi(fmt.Sprintf("%o", value)); err == nil {
			return val
		} else {
			fmt.Println(err)
			return value
		}
	case kBksp:
		strVal := strconv.Itoa(value)
		if len(strVal) < 2 {
			return 0
		} else {
			val, _ := strconv.Atoi(strVal[:len(strVal)-1])
			return val
		}
	case kReplace:
		strVal := strconv.Itoa(value)
		visual := strings.ReplaceAll(strVal, string(b.from), string(b.to))
		new, _ := strconv.Atoi(visual)
		return new
	case kDiv:
		divider, err := strconv.Atoi(b.to)

		if err != nil {
			fmt.Println(err)
		}

		return value / divider
	case kMul:
		multiplier, err := strconv.Atoi(b.to)

		if err != nil {
			fmt.Println(err)
		}

		return value * multiplier

	case kAppend:
		strVal := strconv.Itoa(value)
		v, _ := strconv.Atoi(strVal + b.to)
		return v

	default:
		return value
	}
}

func sumReachable(buttons []button, presses int) int {
	seen := map[int]bool{0: true}
	frontier := []int{0}

	for range presses {
		var next []int
		for _, value := range frontier {
			for _, button := range buttons {
				val := press(value, button)

				if _, ok := seen[val]; !ok {
					next = append(next, val)
					seen[val] = true
				}

			}
		}
		frontier = next
	}
	sum := 0

	for v := range seen {
		sum += v
	}
	return sum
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
