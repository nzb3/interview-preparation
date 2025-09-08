package main

import (
	"fmt"
	"sync"
)

func main() {
	RunNTimesConcurrently(10)
}

func RunNTimesConcurrently(n int) {
	wg := new(sync.WaitGroup)

	wg.Add(n)
	for i := range n {
		go func(i int) {
			defer wg.Done()
			fmt.Printf("Gourtine %d\n", i)
		}(i)
	}

	wg.Wait()
}
