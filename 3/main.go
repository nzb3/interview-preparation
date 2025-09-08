package main

import (
	"fmt"
)

func main() {
	arr := []int{1, 2, 3, 4, 5, 7, 8, 99, 155}
	fmt.Println(arr)

	fmt.Println(BinarySearch(arr, 99))
}

func BinarySearch(arr []int, target int) int {
	minIdx := 0
	maxIdx := len(arr) - 1

	for minIdx <= maxIdx {
		midIdx := (minIdx + maxIdx) / 2
		if arr[midIdx] == target {
			return midIdx
		}
		if arr[midIdx] > target {
			maxIdx = midIdx - 1
			continue
		}
		if arr[midIdx] < target {
			minIdx = midIdx + 1
			continue
		}
	}

	return -1
}
