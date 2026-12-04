package shared

import (
	"strconv"
	"strings"
)

func Reverse(s string) string {
	bs := []byte(s)
	for i, j := 0, len(bs)-1; i < j; i, j = i+1, j-1 {
		bs[i], bs[j] = bs[j], bs[i]
	}
	return string(bs)
}

func IntSlice(input []string) []int {
	ints := make([]int, len(input))
	for i, s := range input {
		ints[i], _ = strconv.Atoi(strings.TrimSpace(s))
	}
	return ints
}
