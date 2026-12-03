package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	arr := readInput("data.txt")
	fmt.Println("Part 1:", part1(arr))
	fmt.Println("Part 2:", part2(arr))
}

func readInput(path string) [][]string {
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	arr := [][]string{}
	for _, s := range strings.Fields(string(data)) {
		arr = append(arr, strings.Split(s, ""))
	}

	return arr
}

func at(arr [][]string, i, j int) string {
	if i < 0 || i >= len(arr) || j < 0 || j >= len(arr[i]) {
		return ""
	}
	return arr[i][j]
}

func part1(arr [][]string) int {
	count := 0

	for i := 0; i < len(arr); i++ {
		for j := 0; j < len(arr[i]); j++ {
			if arr[i][j] != "#" {
				continue
			}

			for k := j + 1; k < len(arr[i]); k++ {
				l := k - j
				if at(arr, i, j + l) == "#" && at(arr, i + l, j) == "#" && at(arr, i + l, j + l) == "#" {
					count++
				}
			}
		}
	}

	return count
}

func part2(arr [][]string) int {
	count := 0

	for i := 0; i < len(arr); i++ {
		for j := 0; j < len(arr[i]); j++ {
			if arr[i][j] != "#" {
				continue
			}

			for k := 1; k < len(arr[i]); k++ {
				for l := 0; l < k; l++ {
					if at(arr, i + l, j + k - l) == "#" && at(arr, i + k, j + k - l - l) == "#" && at(arr, i + k - l, j - l) == "#" {
						count++
					}
				}
			}
		}
	}

	return count
}