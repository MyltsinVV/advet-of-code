package main

import (
	"fmt"
)


func main() {
	seed := "jshtfdmc"
	start := 1345
	length := 16
	step := 1

	res := ""
	for i := 0; i < length; i++ {
		p := 100000000000000 + start - 1 + i

		for p >= len(seed) {
			k := 1
			blockStart := len(seed)
			for blockStart+k <= p {
				blockStart += k
				k++
			}
			j := p - blockStart
			p = 2*k - 2 - j
		}
		
		res += string(seed[p])
	}

	for len(seed) < start + length {
		str := ""
		for i := step - 1; i >= 0; i-- {
			str += string(seed[step + i - 1])
		}
		seed += str
		step++
	}
	fmt.Println("Part 1:", seed[start - 1:start + length - 1])
	fmt.Println("Part 2:", res)
}
