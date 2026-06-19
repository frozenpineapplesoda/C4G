package main

import (
	"fmt"
	"os"
)

func main() {
	s, sep := "", ""
	for i, arg := range os.Args[1:] {
		if i%2 == 0 {
			s += sep + arg
			sep = " "
		}

	}
	fmt.Println(s)
}
