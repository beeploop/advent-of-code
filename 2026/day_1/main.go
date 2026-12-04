package main

import (
	"bufio"
	"cmp"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
)

func main() {
	partOne()
	partTwo()
}

func partOne() {
	file, err := os.Open("input.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	lut := map[int]int{}

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		id, err := strconv.Atoi(scanner.Text())
		if err != nil {
			panic(err)
		}

		v, found := lut[id]
		if !found {
			lut[id] = 1
			continue
		}

		lut[id] = v + 1
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	keys := slices.Collect(maps.Keys(lut))

	slices.SortFunc(keys, func(a, b int) int {
		return cmp.Compare(lut[b], lut[a])
	})

	topThree := make([]int, 3)
	for i := range 3 {
		topThree[i] = keys[i]
	}

	res := topThree[0] * topThree[1] * topThree[2]
	fmt.Println(res)
}

func partTwo() {
	file, err := os.Open("input.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	lut := map[int]int{}

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		id, err := strconv.Atoi(scanner.Text())
		if err != nil {
			panic(err)
		}

		v, found := lut[id]
		if !found {
			lut[id] = 1
			continue
		}

		lut[id] = v + 1
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	keys := slices.Collect(maps.Keys(lut))

	slices.SortFunc(keys, func(a, b int) int {
		return cmp.Compare(lut[a], lut[b])
	})

	topThree := make([]int, 3)
	for i := range 3 {
		topThree[i] = keys[i]
	}

	res := topThree[0] * topThree[1] * topThree[2]
	fmt.Println(res)
}
