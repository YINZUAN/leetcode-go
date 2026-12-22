package main

import "fmt"

func longestConsecutive(nums []int) int {
	numSet := make(map[int]bool)
	for _, num := range nums {
		numSet[num] = true
	}
	longestLen := 0
	for num := range numSet {
		if !numSet[num-1] {
			currNum := num
			curLen := 1
			for numSet[currNum+1] {
				currNum++
				curLen++
			}
			if curLen > longestLen {
				longestLen = curLen
			}
		}
	}
	return longestLen
}

func main() {
	fmt.Println(longestConsecutive([]int{100, 4, 200, 1, 3, 2}))
}