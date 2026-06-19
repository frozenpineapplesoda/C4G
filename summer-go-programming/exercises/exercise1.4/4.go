package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	filing := make(map[string]string)
	counts := make(map[string]int)
	files := os.Args[1:]
	if len(files) == 0 {
		countLines(os.Stdin, counts, filing)
	} else {
		for _, arg := range files {
			f, err := os.Open(arg)
			if err != nil {
				fmt.Fprintf(os.Stderr, "dup2: %v\n", err)
			}
			countLines(f, counts, filing)
			f.Close()
		}
	}
	for line, n := range counts {
		if n > 1 {
			fmt.Printf("%d\t%s\t%s\n", n, line, filing[line])
		}
	}

}
func countLines(f *os.File, counts map[string]int, filing map[string]string) {
	input := bufio.NewScanner(f)
	for input.Scan() {
		counts[input.Text()]++
		fileName := f.Name()

		// 2. ONLY add the file name if it isn't already in the string
		if !strings.Contains(filing[input.Text()], fileName) {
			// Added a space " " so multiple files don't smash together
			filing[input.Text()] += " " + fileName
		}
	}

}
