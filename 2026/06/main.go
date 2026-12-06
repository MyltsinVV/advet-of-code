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
	grid := getGrid(arr)
	fmt.Println("Part 1:", part1(grid))
	fmt.Println("Part 2:", part2(grid, [2]int{47, 30}, [2]int{29, 59}, [2]int{56, 35}, 2026))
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

func part2(grid [][]int, p1, p2, p3 [2]int, target int) string {
	n := len(grid)
	pos := map[int][2]int{}
	for i := range n {
		for j := range n {
			pos[grid[i][j]] = [2]int{i, j}
		}
	}

	// сдвиги в сетке относительно лампы 1
	r1, c1 := pos[1][0], pos[1][1]
	dr2, dc2 := pos[2][0]-r1, pos[2][1]-c1
	dr3, dc3 := pos[3][0]-r1, pos[3][1]-c1

	// сдвиги на плоскости относительно лампы 1
	X2, Y2 := p2[0]-p1[0], p2[1]-p1[1]
	X3, Y3 := p3[0]-p1[0], p3[1]-p1[1]

	// «шаг вниз» (ux, uy) и «шаг вправо» (vx, vy)
	det := dr2*dc3 - dr3*dc2
	ux := (X2*dc3 - X3*dc2) / det
	vx := (dr2*X3 - dr3*X2) / det
	uy := (Y2*dc3 - Y3*dc2) / det
	vy := (dr2*Y3 - dr3*Y2) / det

	// шагаем от лампы 1 до нужной
	rt, ct := pos[target][0]-r1, pos[target][1]-c1
	x := p1[0] + rt*ux + ct*vx
	y := p1[1] + rt*uy + ct*vy

	return fmt.Sprintf("%d,%d", x, y)
}