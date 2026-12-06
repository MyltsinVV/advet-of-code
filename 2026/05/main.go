package main

import (
	"fmt"
	"strconv"
	"strings"
)

func add(a int) func(n int) int {
	return func(n int) int {
		return n * 10 + a
	}
}

func mul(a int) func(n int) int {
	return func(n int) int {
		return n * a
	}
}

func div(a int) func(n int) int {
	return func(n int) int {
		return n / a
	}
}

func replace(a, b string) func(n int) int {
	return func(n int) int {
		str := strconv.Itoa(n)
		str = strings.ReplaceAll(str, a, b)
		newN, _ := strconv.Atoi(str)

		return newN
	}
}

func oct() func(n int) int {
	return func(n int) int {
		str := strconv.FormatInt(int64(n), 8)
		newN, _ := strconv.Atoi(str)

		return newN
	}
}

func bksp() func(n int) int {
	return func(n int) int {
		return n / 10
	}
}

func main() {
	buttons := map[string]func(int) int{
		/*"[9]": add(9),
		"[*9]": mul(9),
		"[/2]": div(2),
		"[1->9]": replace("1", "9"),
		"[oct]": oct(),
		"[bksp]": bksp(),*/
		"[9]": add(9),
		"[bksp]": bksp(),
		"[oct]": oct(),
		"[1->9]": replace("1", "9"),
		"[4]": add(4),
		"[/3]": div(3),
		"[*7]": mul(7),
		"[*9]": mul(9),
		"[0->7]": replace("0", "7"),
	}

	fmt.Println("Part 1:", part1(buttons))
	fmt.Println("Part 2:", part2(buttons))
}



func part1(buttons map[string]func(int) int) int {
	seen := map[int]bool{0: true}
	level := []int{0}

	for range 3 {
		next := []int{}

		for _, x := range level {
			for _, b := range buttons {
				n := b(x)
				if !seen[n] {
					seen[n] = true
					next = append(next, n)
				}
			}
		}

		level = next
	}
	
	sum := 0
	for key := range seen {
		sum += key
	}

	return sum
}

func part2(buttons map[string]func(int) int) int {
	seen := map[int]bool{0: true}
	level := []int{0}

	for len(level) > 0 {
		next := []int{}

		for _, x := range level {
			for _, b := range buttons {
				n := b(x)
				if n <= 9999 && !seen[n] {
					seen[n] = true
					next = append(next, n)
				}
			}
		}

		level = next
	}
	
	sum := 0
	for key := range seen {
		sum += key
	}

	return sum
}