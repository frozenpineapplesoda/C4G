package main

import (
	"fmt"
)

func reverse(s []int) {
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
}

func rotate(l []int, x int) []int {
	return append(l[x:], l[:x]...)
}

func main() {
	a := [...]int{0, 1, 2, 3, 4, 5}
	fmt.Println(rotate(a[:], 1))
	fmt.Println(rotate(a[:], 2))
	fmt.Println(rotate(a[:], 4))
}

// 0, 1, 2, 3, 4, 5
// 1, 2, 3, 4, 5, 0
// 3, 4, 5, 0, 1, 2
