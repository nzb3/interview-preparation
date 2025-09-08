package main

import "fmt"

func main() {
	s := make([]int, 3, 4) // Длина 3, capacity 4
	s[0], s[1], s[2] = 1, 2, 3
	modifySlice(s)
	fmt.Println(s)
}

func modifySlice(s []int) {
	s = append(s, 4)
	s[0] = 100
}
