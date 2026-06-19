package main

import (
	"fmt"
	"os"
	"strconv"

	"summer-go-programming/exercises/exercise2.2/lengthconv"
)

func main() {
	for _, arg := range os.Args[1:] {
		t, err := strconv.ParseFloat(arg, 64)
		if err != nil {
			fmt.Fprintf(os.Stderr, "cf: %v\n", err)
		}
		y := lengthconv.Yards(t)
		m := lengthconv.Meters(t)
		fmt.Printf("%s = %s, %s = %s\n",
			y, lengthconv.YToM(y), m, lengthconv.MToY(m))
	}
}
