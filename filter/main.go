package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

func main() {
	input := make(chan int)
	var wg sync.WaitGroup

	// Producer: sends random numbers 0-99
	go func() {
		rand.Seed(time.Now().UnixNano())
		for i := 0; i < 20; i++ {
			input <- rand.Intn(100)
			time.Sleep(50 * time.Millisecond) // Simulate work
		}
		close(input)
	}()

	// Filter pipeline:
	// 1. Only even numbers
	// 2. Numbers greater than 50
	// 3. Convert to string
	evenCh := Filter(input, func(n int) bool {
		return n%2 == 0
	})

	// Consumer
	wg.Add(1)
	go func() {
		defer wg.Done()
		for v := range evenCh {
			fmt.Println(v)
			time.Sleep(100 * time.Millisecond) // Simulate processing
		}
		fmt.Println("Consumer: channel closed")
	}()

	wg.Wait()
	fmt.Println("Program completed")
}

func Filter[T any](inputCh <-chan T, fn func(T) bool) <-chan T {
	outputCh := make(chan T)

	go func() {
		defer close(outputCh)
		for v := range inputCh {
			if fn(v) {
				outputCh <- v
			}
		}
	}()

	return outputCh
}
