package main

import (
	"fmt"
)

func main() {
	arr := []int{2, 3, 1, 66, 12, 32, 11, 32}
	fmt.Println(BubbleSort(arr))
}

func BubbleSort(arr []int) []int {
	for i := 0; i < len(arr)-1; i++ {
		for j := i + 1; j < len(arr); j++ {
			if arr[i] > arr[j] {
				arr[i], arr[j] = arr[j], arr[i]
			}
		}
	}
	return arr
}
