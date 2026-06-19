package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"unicode"
	"unicode/utf8"
)

func main() {
	counts := make(map[rune]int)
	var utflen [utf8.UTFMax + 1]int
	invalid := 0
	in := bufio.NewReader(os.Stdin)
	for {
		r, n, err := in.ReadRune()
		if err == io.EOF {
			break
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "charcount: %v\n", err)
			os.Exit(1)
		}
		if r == unicode.ReplacementChar && n == 1 {
			invalid++
			continue
		}
		counts[r]++
		utflen[n]++
	}
	fmt.Printf("run\tcount\n")
	var lettercount int
	var digitcount int
	var othercount int
	for c, n := range counts {
		if unicode.IsLetter(c) {
			lettercount++
		}
		if unicode.IsDigit(c) {
			digitcount++
		}
		if !unicode.IsLetter(c) && !unicode.IsDigit(c) {
			othercount++
		}
		fmt.Printf("%q\t%d\n", c, n)
	}
	fmt.Printf("#letters\t#digits\t#other\n")
	fmt.Print("%d\t%d\t%d\n", lettercount, digitcount, othercount)
	fmt.Print("\nlen\tcount\n")
	for i, n := range counts {
		if i > 0 {
			fmt.Printf("%d\t%d\n", i, n)
		}
	}
	if invalid > 0 {
		fmt.Printf("\n%d invalid UTF-8 character\n", invalid)
	}
}
