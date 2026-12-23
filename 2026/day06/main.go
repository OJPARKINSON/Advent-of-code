package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	fmt.Println("Part 1: ", part1(readInput("./input1.txt")))
}

func part1(rows []string) string {
	adj := map[string]map[string]struct{}{}
	link := func(a, b string) {
		if adj[a] == nil {
			adj[a] = map[string]struct{}{}
		}
		adj[a][b] = struct{}{}
	}

	for _, row := range rows {
		start, rest, ok := strings.Cut(row, "-")
		if !ok {
			continue
		}
		for _, cTo := range strings.Split(rest, ",") {
			link(start, cTo)
			link(cTo, start)
		}
	}

	deg := map[string]int{}
	for k, val := range adj {
		deg[k] = len(val)
	}

	for len(deg) > 1 {
		var ring []string
		for k, v := range deg {
			if v < 4 {
				ring = append(ring, k)
			}
		}

		fmt.Println(ring)

		if len(ring) == 0 {
			return ""
		}

		for _, k := range ring {
			delete(deg, k)
		}

		for _, k := range ring {
			for n := range adj[k] {
				if _, alive := deg[n]; alive {
					deg[n]--
				}
			}
		}
	}

	for k := range deg {
		return k
	}
	return ""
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
