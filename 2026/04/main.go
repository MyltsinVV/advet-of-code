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

func part1(arr []string) int {
	count := 0

	for _, s := range arr {
		for p := 1; p <= len(s); p++ {
			if fits(s, p) {
				count += p
				break
			}
		}
	}

	return count
}

func fits(s string, p int) bool {
	slot := make([]rune, p)

	for i, c := range s {
		if c == '?' {
			continue
		}
		
		g := i % p
		if slot[g] == 0 {
			slot[g] = c
		} else if slot[g] != c {
			return false
		}
	}

	return true
}

func part2(arr []string) int {
	return part1([]string{strings.Join(arr, "")})
}