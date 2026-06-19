package main

import (
	"crypto/sha256"
	"fmt"
	"summer-go-programming/Ch2/2.6/popcount"
)

func main() {
	c1 := sha256.Sum256([]byte("x"))
	c2 := sha256.Sum256([]byte("X"))
	fmt.Printf("%x\n%x\n%t\n%T\n", c1, c2, c1 == c2, c1)
	differentBits := 0
	for i := 0; i < len(c1); i++ {
		diffByte := c1[i] ^ c2[i]
		differentBits += popcount.Popcount(uint64(diffByte))
	}
	fmt.Printf("Number of differing bits: %d\n", differentBits)
}
