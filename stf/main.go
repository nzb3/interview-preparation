package main

import (
	"fmt"
)

func main() {
	arr := make([]int, 0, 3)
	fmt.Printf("%p\n", &arr)
	addInteger(&arr, 1)
	//addInteger(arr, 2)
	//addInteger(arr, 3)
	fmt.Println(arr) // 1, 2, 3
}
func addInteger(arr *[]int, n int) {
	fmt.Printf("%p\n", &arr)
	*arr = append(*arr, n)
	fmt.Printf("%p\n", &arr)
}
