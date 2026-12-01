package main

import (
	"slices"
	"fmt"
	"os"
	"strings"
	"strconv"
)

func main() {
	data, err := os.ReadFile("data.txt")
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

	fmt.Println(arr[0][0] * arr[1][0] * arr[2][0])
}