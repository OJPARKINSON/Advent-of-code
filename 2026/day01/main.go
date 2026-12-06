package main

import (
	"bufio"
	"cmp"
	"fmt"
	"os"
	"slices"
	"strconv"
)

func main() {
	fmt.Println("Welcome to the advent of code 2026 season!")

	fmt.Println("Part 1: ", findContainerTypes(func(i, j gizmo) int {
		return cmp.Compare(j.count, i.count)
	}))
	fmt.Println("Part 2: ", findContainerTypes(func(i, j gizmo) int {
		return cmp.Compare(i.count, j.count)
	}))

}

type gizmo struct {
	id    int
	count int
}

func findContainerTypes(cmp func(i gizmo, j gizmo) int) int {
	containerIds := readInput("./input1.txt")

	var gizmos []gizmo
	for k, v := range containerIds {
		gizmos = append(gizmos, gizmo{id: k, count: v})
	}

	slices.SortFunc(gizmos, cmp)

	return gizmos[0].id * gizmos[1].id * gizmos[2].id
}

func readInput(path string) map[int]int {
	file, err := os.Open(path)
	if err != nil {
		panic("failed to open input")
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	containerIds := make(map[int]int)

	for scanner.Scan() {
		id, err := strconv.Atoi(scanner.Text())
		if err != nil {
			fmt.Println("failed to parse", scanner.Text())
		}

		containerIds[id]++
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	return containerIds
}
