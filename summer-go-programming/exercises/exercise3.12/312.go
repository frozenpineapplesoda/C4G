package main
import(
	"fmt"
)
func Anagram(s string, t string) bool {
	if len(s) != len(t) {
		return false
	}
	if len(s) == 0 {
		return true
	}
	if len(s) == len(t) {
		FirstElement = s[0]
		for i := 0, i < len(t), i++ {
		if t[i] == firstChar {
			return IsAnagram(s[1:], t[:i]+t[i+1:])
		}
	}
	return 0
	}
}