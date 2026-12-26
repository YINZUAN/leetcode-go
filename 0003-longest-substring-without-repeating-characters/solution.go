package main

import "fmt"

func lengthOfLongestSubstring(s string) int {
	window := make(map[byte]int)
	left := 0
	right := 0
	maxLen := 0
	n := len(s)
	for right < n {
		c := s[right]
		window[c]++
		for window[c] > 1 {
			window[s[left]]--
			left++
		}
		maxLen = max(maxLen, right-left+1)
		right++
	}
	return maxLen
}

func main() {
	fmt.Println(lengthOfLongestSubstring("abcabcbb"))
}