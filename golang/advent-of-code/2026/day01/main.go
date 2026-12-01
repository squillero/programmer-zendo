// Advent of Code 2026 | https://adventofcode.com/2026/day/1
// Author: Giovanni Squillero <giovanni.squillero@polito.it>
// Copyright © 2026 Giovanni Squillero / Politecnico di Torino
// Free under certain conditions — see the license for details.

package main

import (
	"fmt"
	"log"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

const fileName string = "day01-input.txt"

// readContainers counts how often each container id appears in the input file.
func readContainers(name string) map[int]int {
	data, err := os.ReadFile(name)
	if err != nil {
		log.Fatal(err)
	}
	usage := make(map[int]int)
	for _, field := range strings.Fields(string(data)) {
		id, err := strconv.Atoi(field)
		if err != nil {
			log.Fatal(err)
		}
		usage[id]++
	}
	return usage
}

// prod returns the product of the values (1 for none).
func prod(values []int) int {
	result := 1
	for _, v := range values {
		result *= v
	}
	return result
}

func main() {
	usage := readContainers(fileName)
	byUsage := slices.SortedFunc(maps.Keys(usage), func(a, b int) int { return usage[a] - usage[b] })
	fmt.Println(prod(byUsage[max(len(byUsage)-3, 0):]))
	fmt.Println(prod(byUsage[:min(3, len(byUsage))]))
}
