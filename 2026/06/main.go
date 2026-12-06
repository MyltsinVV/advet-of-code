package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

func main() {
	arr := readInput("data.txt")
	gird := getGrid(arr)
	fmt.Println("Part 1:", part1(gird))
	fmt.Println("Part 2:", part2(arr))
}

func getGrid(arr []string) [][]int {
	m := map[int]map[int]bool{}

	for _, item := range arr {
		a := strings.Split(item, "-")
		l, _ := strconv.Atoi(a[0])
		b := strings.Split(a[1], ",")

		for _, c := range b {
			r, _ := strconv.Atoi(c)
			if m[l] == nil {
				m[l] = map[int]bool{}
			}
			m[l][r] = true
			
			if m[r] == nil {
				m[r] = map[int]bool{}
			}
			m[r][l] = true
		}
	}

	angle := 0
	n := int(math.Sqrt(float64(len(m))))

	for i, item := range m {
		if len(item) == 2 {
			angle = i
		}
	}

	used := map[int]bool{angle: true}
	grid := make([][]int, n)
	for i := range grid {
		grid[i] = make([]int, n)
	}

	grid[0][0] = angle
	i := 0
	for k := range m[angle] {
		used[k] = true
		if i == 0 {
			grid[1][0] = k
		} else {
			grid[0][1] = k
		}
		i++
	}

	for j := 2; j < n; j++ {
		for k := range m[grid[0][j-1]] {
			if !used[k] && len(m[k]) < 4 {
				grid[0][j] = k
				used[k] = true
				break
			}
		}
	}

	for i := 2; i < n; i++ {
		for k := range m[grid[i - 1][0]] {
			if !used[k] && len(m[k]) < 4 {
				grid[i][0] = k
				used[k] = true
				break
			}
		}
	}

	for i := 1; i < n; i++ {
		for j := 1; j < n; j++ {
			up, left, diag := grid[i-1][j], grid[i][j-1], grid[i-1][j-1]
			for k := range m[up] {
				if m[left][k] && k != diag {
					grid[i][j] = k
				}
			}
		}
	}

	return grid
}

func readInput(path string) []string {
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	arr := []string{}
	for _, s := range strings.Fields(string(data)) {
		arr = append(arr,s)
	}

	return arr
}

func part1(grid [][]int) int {
	n := len(grid)

	return grid[n / 2][n / 2]
}

func part2(arr []string) int {
	return 0
}