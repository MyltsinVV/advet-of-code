package main

import (
	"slices"
	"fmt"
	"os"
	"strings"
	"strconv"
)

func main() {
	nums := readInput("data.txt")
	fmt.Println("Part 1:", part1(nums))
	fmt.Println("Part 2:", part2(nums))
}

func readInput(path string) []int {
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	nums := []int{}
	for _, s := range strings.Fields(string(data)) {
		n, err := strconv.Atoi(s)
		if err != nil {
			fmt.Println("не число:", s)
			os.Exit(1)
		}
		nums = append(nums, n)
	}

	return nums
}

func part1(nums []int) int {
	count := map[int]int{}
	arr := [][2]int{}

	for _, n := range nums {
		count[n]++
	}

	for i, n := range count {
		arr = append(arr, [2]int{i, n})
	}

	slices.SortFunc(arr, func(item1, item2 [2]int) int {
		return item2[1] - item1[1]
	})

	return arr[0][0] * arr[1][0] * arr[2][0]
}

func part2(nums []int) int {
	count := map[int]int{}
	arr := [][2]int{}

	for _, n := range nums {
		count[n]++
	}

	for i, n := range count {
		arr = append(arr, [2]int{i, n})
	}

	slices.SortFunc(arr, func(item1, item2 [2]int) int {
		return item1[1] - item2[1]
	})

	return arr[0][0] * arr[1][0] * arr[2][0]
}